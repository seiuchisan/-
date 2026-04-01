package main

import (
	"context"
	"flag"
	"log"
	"net/http"

	"url-shortener/internal/handler"
	"url-shortener/internal/service"
	"url-shortener/internal/store"
)

func main() {
	// Параметры запуска приложения.
	addr := flag.String("addr", ":8080", "http address")
	storageType := flag.String("storage", "memory", "memory or postgres")
	dsn := flag.String("dsn", "", "postgres dsn")
	baseURL := flag.String("base-url", "http://localhost:8080", "base short url")
	flag.Parse()

	var st store.Store
	var err error

	// Выбираем реализацию хранилища по флагу.
	switch *storageType {
	case "memory":
		st = store.NewMemoryStore()
	case "postgres":
		st, err = store.NewPostgresStore(context.Background(), *dsn)
		if err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown storage: %s", *storageType)
	}

	// Собираем сервис и HTTP-обработчики.
	svc := service.New(st, *baseURL)
	h := handler.New(svc)

	log.Printf("listen %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, h.Routes()))
}
