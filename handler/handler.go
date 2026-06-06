package handler

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/ink-pwd/URL-Shortener/consts"
	"github.com/ink-pwd/URL-Shortener/storage"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func Init(client *redis.Client) {
	RedisClient = client
}

func BasicPage(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		html, err := os.ReadFile(consts.PathIndex)
		if err != nil {
			fatalError(err, w)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(html)

	case http.MethodPost:
		url, err := io.ReadAll(r.Body)
		if err != nil {
			fatalError(err, w)
			return
		}
		defer r.Body.Close()
		// add code
		log.Print(string(url))
		//сохраняем и получаем хеш код
		code := storage.Set(RedisClient, string(url))
		// формируем новую ссылку
		link := fmt.Sprintf("http://%s/%s", consts.Server, code)
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(link))
		log.Print(link)

	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	var originalURL, shortID string
	shortID = r.URL.Path[1:] // получаем ID из URL
	originalURL = storage.Get(RedisClient, shortID)
	if originalURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Редиректим на оригинальный сайт
	w.Header().Set("Location", originalURL)
	w.WriteHeader(http.StatusFound)
}

func fatalError(err error, w http.ResponseWriter) {
	log.Printf("Error:\n%s", err)
	w.WriteHeader(http.StatusInternalServerError)
}
