package main

import (
	"log"
	"net/http"
	"time"

	"example.com/go-practice-01/internal/httpdemo"
)

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpdemo.NewHandler(httpdemo.NewStore()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("сервер: http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
