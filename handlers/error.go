package handlers

import (
	"html/template"
	"net/http"
)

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
