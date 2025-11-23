package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/joho/godotenv"
)

var (
	rdb       *redis.Client
	apiKey    string
	cacheTTL  time.Duration
	ctx       = context.Background()
	baseURL   = "https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file found, make sure it's in the same folder")
	}

	apiKey = os.Getenv("VISUAL_CROSSING_KEY")
	if apiKey == "" {
		fmt.Println("WARNING: VISUAL_CROSSING_KEY is empty!")
	}

	// Parse cache expiration as integer seconds, then convert to duration
	cacheTTLSeconds := os.Getenv("CACHE_EXPIRATION")
	if cacheTTLSeconds == "" {
		cacheTTLSeconds = "3600"
	}
	ttlSeconds, err := strconv.Atoi(cacheTTLSeconds)
	if err != nil {
		ttlSeconds = 3600
	}
	cacheTTL = time.Duration(ttlSeconds) * time.Second

	rdb = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	_, err = rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Println("Redis connection error:", err)
	} else {
		fmt.Println("Redis connected successfully")
	}
}

// Fetch from Visual Crossing API
func fetchWeather(location string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/%s?key=%s&unitGroup=metric&include=current,days,alerts", baseURL, location, apiKey)
	fmt.Printf("Requesting URL: %s\n", url)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return result, nil
}

// Get weather with Redis caching
func getWeather(c *gin.Context) {
	location := c.Query("city")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "city is required"})
		return
	}

	// Check cache first
	cached, err := rdb.Get(ctx, location).Result()
	if err == nil {
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &data); err != nil {
			fmt.Printf("Cache unmarshal error for %s: %v\n", location, err)
		} else {
			c.JSON(http.StatusOK, data)
			return
		}
	}

	// Fetch from API
	data, err := fetchWeather(location)
	if err != nil {
		fmt.Printf("Weather fetch error for %s: %v\n", location, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch weather", "details": err.Error()})
		return
	}

	// Save to Redis
	jsonData, err := json.Marshal(data)
	if err != nil {
		fmt.Printf("JSON marshal error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process weather data"})
		return
	}

	if err := rdb.Set(ctx, location, jsonData, cacheTTL).Err(); err != nil {
		fmt.Printf("Redis set error: %v\n", err)
		// Don't fail the request, still return the data
	}

	c.JSON(http.StatusOK, data)
}

func main() {
	r := gin.Default()
	r.GET("/weather", getWeather)
	r.Run(":8080")
}