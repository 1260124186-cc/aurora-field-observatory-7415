package main

import (
	"context"
	"example.com/aurora-field-observatory/internal/app"
	"example.com/aurora-field-observatory/internal/httpapi"
	"log"
	"net/http"
	"os"
)

func main() {
	application := app.New(app.Clock{})
	if err := application.Seed(context.Background()); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("OBSERVATORY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18087"
	}
	server := httpapi.New(application)
	log.Printf("aurora observatory listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Handler()))
}
