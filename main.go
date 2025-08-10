package main

import (
	"net/http"
)

func main() {
	port := "8080"

	mux := http.NewServeMux()

	http.ListenAndServe(":"+port, mux)
}
