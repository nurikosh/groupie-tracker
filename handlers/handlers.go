package handlers

import (
	"html/template"
	"net/http"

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

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
}
