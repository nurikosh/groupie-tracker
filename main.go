package main

import (
	"groupie-tracker/internal/handlers"
	"net/http"
)

type Artist struct {
	ID           int                 `json:"id"`
	Image        string              `json:"image"`
	Name         string              `json:"name"`
	Members      []string            `json:"members"`
	CreationDate int                 `json:"creationDate"`
	FirstAlbum   string              `json:"firstAlbum"`
	Relations    map[string][]string `json:"relations"`
}

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

func main() {
	port := "8080"

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomeHandler)

	http.ListenAndServe(":"+port, mux)
}
