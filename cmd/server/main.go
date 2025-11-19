package main

import (
    "flag"
    "log"
    "net/http"
    "time"

    "github.com/sophina/url-shortener/internal/hashid"
    "github.com/sophina/url-shortener/internal/httpapi"
    "github.com/sophina/url-shortener/internal/shortener"
    "github.com/sophina/url-shortener/internal/storage"
)

func main() {
    var (
        addr     = flag.String("addr", ":8080", "address to bind the HTTP server to")
        dataFile = flag.String("data", "data/links.json", "path to the JSON file used for persistence")
        baseURL  = flag.String("base-url", "http://localhost:8080", "base URL used when returning shortened links")
        hashSalt = flag.String("hash-salt", "url-shortener", "salt added before hashing to generate short IDs")
    )
    flag.Parse()

    store, err := storage.NewFileStore(*dataFile)
    if err != nil {
        log.Fatalf("unable to initialize storage: %v", err)
    }

    generator := hashid.NewGenerator(*hashSalt, time.Now)
    service := shortener.NewService(store, generator, *baseURL)

    handler := httpapi.NewHandler(service)

    srv := &http.Server{
        Addr:         *addr,
        Handler:      handler.Router(),
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.Printf("URL shortener listening on %s", *addr)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}
