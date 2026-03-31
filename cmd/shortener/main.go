package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"url-shortener/internal/handler"
	"url-shortener/internal/storage"
)

func main() {
	storageType := flag.String("storage", "memory", "storage type: memory or postgres")
	port := flag.String("port", "8080", "server port")
	flag.Parse()

	var store storage.Storage

	switch *storageType {
	case "memory":
		store = storage.NewMemoryStorage()
		log.Println("using in-memory storage")
	case "postgres":
		host := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "postgres")
		password := getEnv("DB_PASSWORD", "postgres")
		dbname := getEnv("DB_NAME", "shortener")

		var err error
		store, err = storage.NewPostgresStorage(host, dbPort, user, password, dbname)
		if err != nil {
			log.Fatalf("failed to connect to postgres: %v", err)
		}
		log.Println("using postgres storage")
	default:
		log.Fatalf("unknown storage type: %s", *storageType)
	}

	h := handler.NewHandler(store)

	http.HandleFunc("/shorten", h.Shorten)
	http.HandleFunc("/", h.Expand)

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
