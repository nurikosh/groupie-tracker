package handlers

import (
	"html/template"
	"net/http"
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

	err = tmp.Execute(w, nil)
	if err != nil {
		ErrorRenderPage(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
