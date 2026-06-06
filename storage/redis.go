package storage

import (
	"context"
	"log"
	"time"

	"github.com/ink-pwd/URL-Shortener/consts"
	"github.com/redis/go-redis/v9"
)

func PingRedis(r *redis.Client) bool {
	ping, err := r.Ping(context.Background()).Result()

	if err != nil {
		log.Printf("Error: %s", err)
		return false
	}
	log.Print(ping)

	return true
}

func Set(r *redis.Client, url string) string {
	code := getMD5(url)

	err := r.Set(context.Background(), code, url, time.Duration(consts.Time)*time.Hour).Err()
	if err != nil {
		log.Printf("Error: %s", err)
		return ""
	}

	return code
}

func Get(r *redis.Client, shortID string) string {
	// Ищем в Redis оригинальный URL
	originalURL, err := r.Get(context.Background(), shortID).Result()
	if err != nil {
		return ""
	}
	return originalURL
}
