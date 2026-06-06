package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ink-pwd/URL-Shortener/consts"
	"github.com/ink-pwd/URL-Shortener/handler"
	"github.com/ink-pwd/URL-Shortener/storage"
	"github.com/redis/go-redis/v9"
)

func main() {
	var err error

	mux := http.NewServeMux()

	client := redis.NewClient(&redis.Options{
		Addr:     consts.RedisAddr,
		Password: "", // No password set
		DB:       0,  // Use default DB
	})
	if !storage.PingRedis(client) {
		return
	}
	handler.Init(client)

	mux.HandleFunc("/", handler.BasicPage)
	mux.HandleFunc(fmt.Sprintf("/{%s}", consts.ShortURLParam), handler.RedirectHandler)
	err = http.ListenAndServe(consts.Server, mux)
	if err != nil {
		log.Printf("Fatal error: %s", err)
		return
	}
}
