package handlers

import (
	"html/template"
	"net/http"
	"sync"

	"groupie-tracker/data"
	"groupie-tracker/utils"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorRenderPage(w, "Page Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		ErrorRenderPage(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tmp, err := template.ParseFiles("templates/index.html")
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	artists, err := utils.FetchArtist()
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
	}

	err = tmp.Execute(w, artists)
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		ErrorRenderPage(w, "400: Bad Request", http.StatusNotFound)
		return
	}

	var wg sync.WaitGroup

	var artist data.Artists
	var relation data.Relation
	var artistDates data.Date
	var artistLocations data.Location
}

func ErrorRenderPage(w http.ResponseWriter, errMes string, statusCode int) {
	w.WriteHeader(statusCode)

	tmp, err := template.ParseFiles("templates/error.html")
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	data := struct {
		StatusCode int
		ErrMes     string
	}{
		StatusCode: statusCode,
		ErrMes:     errMes,
	}

	err = tmp.Execute(w, data)
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
