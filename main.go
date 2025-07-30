package main

import (
	"net/http"

	"groupie-tracker/handlers"
)

func main() {
	port := "8080"

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomeHandler)

	http.ListenAndServe(":"+port, mux)
}
