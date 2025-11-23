# Weather API Wrapper Service

A production-ready weather API wrapper built with Go and Gin, leveraging Redis caching for optimal performance. This service provides seamless integration with Visual Crossing's weather data while reducing API calls and improving response times through intelligent caching.

**Project Reference:** [Weather API](https://roadmap.sh/projects/weather-api-wrapper-service)

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)

## Overview

This service abstracts the complexity of weather data retrieval by providing a simple HTTP interface with built-in caching capabilities. By leveraging Redis, the service minimizes external API calls, reduces latency, and improves reliability through configurable cache expiration policies.

The architecture prioritizes reliability, scalability, and ease of deployment, making it suitable for both development and production environments.

## Features

- **Weather Data Aggregation**: Fetches current conditions, daily forecasts, and weather alerts from Visual Crossing API
- **Redis Caching**: Configurable TTL-based caching to minimize API rate limiting and improve response times
- **Error Handling**: Comprehensive error handling with detailed logging for debugging and monitoring
- **Metric Units**: Returns weather data in metric units by default
- **Lightweight Framework**: Built with Gin for minimal overhead and maximum performance
- **Environment Configuration**: Flexible configuration through environment variables

## Prerequisites

Before proceeding with installation, ensure your system meets the following requirements:

- **Go**: Version 1.18 or higher
- **Redis**: Version 6.0 or higher (local or remote instance)
- **API Key**: Active Visual Crossing API key
- **Git**: For cloning the repository

## Installation

### 1. Clone the Repository

```bash
git clone https://github.com/ParsaSoroush/Weather-API.git
cd weather-api
```

### 2. Install Go Dependencies

Navigate to the project directory and fetch all required Go modules:

```bash
go mod download
go mod tidy
```

This will install the following dependencies:
- `github.com/gin-gonic/gin` - HTTP web framework
- `github.com/redis/go-redis/v9` - Redis client
- `github.com/joho/godotenv` - Environment variable loader

### 3. Set Up Environment Variables

Create a `.env` file in the project root directory with the following configuration:

```env
# Visual Crossing API Configuration
VISUAL_CROSSING_KEY=your_api_key_here

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

# Cache Configuration (in seconds)
CACHE_EXPIRATION=3600
```

**Configuration Details:**
- `VISUAL_CROSSING_KEY`: Obtain from [Visual Crossing](https://www.visualcrossing.com/) after account creation
- `REDIS_ADDR`: Format as `host:port` (default: `localhost:6379`)
- `REDIS_PASSWORD`: Leave empty for local Redis without authentication
- `CACHE_EXPIRATION`: Time in seconds before cache entries expire (default: 3600 seconds / 1 hour)

### 4. Verify Redis Connection

Ensure Redis is running before starting the service:

```bash
# For local Redis
redis-cli ping
# Expected output: PONG
```

### 5. Build and Run

Build the application:

```bash
go build -o weather-api main.go
```

Run the service:

```bash
./weather-api
```

You should see output similar to:

```
Redis connected successfully
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Listening and serving HTTP on :8080
```

## Configuration

### Environment Variables Reference

| Variable | Type | Default | Description |
|----------|------|---------|-------------|
| `VISUAL_CROSSING_KEY` | string | — | Visual Crossing API authentication key (required) |
| `REDIS_ADDR` | string | `localhost:6379` | Redis server address and port |
| `REDIS_PASSWORD` | string | (empty) | Redis authentication password |
| `CACHE_EXPIRATION` | integer | `3600` | Cache TTL in seconds |

### Cache Strategy

The service implements a cache-aside pattern:

1. **Cache Hit**: Return cached data immediately (milliseconds)
2. **Cache Miss**: Fetch from API, cache result, return data
3. **Expiration**: Automatic removal after TTL expires
4. **Failure Handling**: API errors don't cache; successful requests always cache

## Usage

### Starting the Service

```bash
./weather-api
```

The service listens on `http://localhost:8080` by default.

### Making API Requests

Query weather data using the `/weather` endpoint:

```bash
curl "http://localhost:8080/weather?city=London"
```

### Request Parameters

| Parameter | Type | Required | Example |
|-----------|------|----------|---------|
| `city` | string | Yes | `London`, `New York`, `Tokyo` |

### Response Format

Successful requests return JSON containing:

```json
{
  "address": "London, UK",
  "latitude": 51.5085,
  "longitude": -0.1257,
  "timezone": "GMT",
  "current": {
    "temperature": 12.5,
    "humidity": 75,
    "conditions": "Partly cloudy"
  },
  "days": [
    {
      "datetime": "2024-01-15",
      "tempmax": 14.2,
      "tempmin": 8.9,
      "description": "Mostly clear"
    }
  ],
  "alerts": []
}
```

### Error Responses

Missing required parameters:

```json
{
  "error": "city is required"
}
```

API or server errors:

```json
{
  "error": "failed to fetch weather",
  "details": "API returned status 400: Invalid location"
}
```