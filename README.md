# URL Shortener

A simple URL shortener written in Go.

The application accepts a long URL, generates a short identifier using an MD5 hash, stores the mapping in Redis, and redirects users to the original URL.

## Features

* URL shortening
* MD5-based hash generation
* Redis storage
* Automatic expiration after 1 hour (TTL)
* Docker support
* Docker Compose support
* Fast HTTP redirects

## Technologies

* Go
* Redis
* Docker
* Docker Compose
* net/http

## How It Works

1. User submits a long URL.
2. The application generates a short hash.
3. The URL mapping is stored in Redis with a 1-hour TTL.
4. Visiting the shortened URL redirects the user to the original address.
5. Redis automatically removes expired entries.

## Run with Docker Compose

```bash
docker-compose up --build
```

The command builds and starts both the Go application and Redis container.

## Project Goal

This project was created to practice backend development with Go, Redis integration, HTTP handling, containerization with Docker, and service orchestration using Docker Compose.
