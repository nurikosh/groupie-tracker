package handlers

import "net/http"

func Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HomeHandler)
	mux.HandleFunc("/artist", ArtistHandler)
	return mux
}
