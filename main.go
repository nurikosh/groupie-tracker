package main

import (
	"groupie-tracker/internal/handlers"
	"net/http"
)

func main() {
	port := "8080"

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomeHandler)

	http.ListenAndServe(":"+port, mux)
}
