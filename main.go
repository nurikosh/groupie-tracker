package main

import (
	"log"
	"net/http"

	"groupie-tracker/handlers"
)

func main() {
	port := "8080"
	mux := handlers.Router()
	staticHandler := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))
	log.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":"+port, mux)
}
