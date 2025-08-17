package main

import (
	"log"
	"net/http"

	"groupie-tracker/handlers"
)

func main() {
	port := "8080"

	mux := handlers.Router()
	log.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":"+port, mux)
}
