package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strings"
	"sync"

	"groupie-tracker/data"
	"groupie-tracker/utils"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorRenderPage(w, http.StatusNotFound, "Page Not Found")
		return
	}
	if r.Method != http.MethodGet {
		ErrorRenderPage(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	tmp, err := template.ParseFiles("templates/index.html")
	if err != nil {
		ErrorRenderPage(w, http.StatusInternalServerError, "Internal server error")
	}

	artists, err := utils.FetchArtist()
	if err != nil {
		ErrorRenderPage(w, http.StatusInternalServerError, "Internal server error")
	}

	err = tmp.Execute(w, artists)
	if err != nil {
		ErrorRenderPage(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		ErrorRenderPage(w, http.StatusNotFound, "400: Bad Request")
		return
	}

	type fetchErr struct {
		Code int
		Err  error
	}

	var wg sync.WaitGroup

	var artist data.Artists
	var relation data.Relation
	var artistDates data.Date
	var artistLocations data.Location

	errChan := make(chan fetchErr, 4)

	wg.Add(4)

	go func() {
		defer wg.Done()
		result, StatusCode, err := utils.FetchID(id, utils.FetchArtist)
		if err != nil {
			errChan <- fetchErr{Code: StatusCode, Err: err}
			return
		}
		artist = result
	}()

	go func() {
		defer wg.Done()
		result, StatusCode, err := utils.FetchID(id, utils.FetchRelation)
		rel := result.DatesLocations
		newMap := make(map[string][]string)

		for key, val := range rel {
			runes := []rune(key)
			for i, ch := range runes {
				if ch == '-' {
					runes[i+1] = rune(runes[i+1] - 32)
				}
				if ch == '_' {
					runes[i+1] = rune(runes[i+1] - 32)
				}
			}
			runes[0] = rune(runes[0] - 32)
			newKey := strings.Replace(string(runes), "_", " ", -1)
			newKey = strings.Replace(newKey, "-", ", ", -1)

			newMap[newKey] = val
		}

		if err != nil {
			errChan <- fetchErr{Code: StatusCode, Err: err}
			return
		}
		result.DatesLocations = newMap
		relation = result
	}()
	go func() {
		defer wg.Done()
		result, StatusCode, err := utils.FetchID(id, utils.FetchDate)
		for i, loc := range result.Dates {
			loc = strings.Replace(loc, "*", "", -1)
			result.Dates[i] = loc
		}
		if err != nil {
			errChan <- fetchErr{Code: StatusCode, Err: err}
			return
		}
		artistDates = result
	}()
	go func() {
		defer wg.Done()
		result, StatusCode, err := utils.FetchID(id, utils.FetchLocation)
		for i, loc := range result.Locations {
			runes := []rune(loc)
			for i, ch := range runes {
				if ch == '-' {
					runes[i+1] = rune(runes[i+1] - 32)
				}
				if ch == '_' {
					runes[i+1] = rune(runes[i+1] - 32)
				}
			}
			runes[0] = rune(runes[0] - 32)
			loc = string(runes)

			loc = strings.Replace(loc, "_", " ", -1)
			loc = strings.Replace(loc, "-", ", ", -1)
			result.Locations[i] = loc
		}
		if err != nil {
			errChan <- fetchErr{Code: StatusCode, Err: err}
			return
		}
		artistLocations = result
	}()

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		for fetchErr := range errChan {
			log.Printf("Fetch error (code %d): %v\n", fetchErr.Code, fetchErr.Err)
			ErrorRenderPage(w, fetchErr.Code, "400: Bad Request")
			break
		}
		return
	}
	type PageData struct {
		Artist    data.Artists
		Relations data.Relation
		Dates     data.Date
		Locations data.Location
	}

	pageData := PageData{
		Artist:    artist,
		Relations: relation,
		Dates:     artistDates,
		Locations: artistLocations,
	}
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(pageData); err != nil {
			log.Println("Error encoding JSON:", err)
			ErrorRenderPage(w, http.StatusInternalServerError, "500: Internal Server Error")
		}
		return
	}
	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		log.Println("Error parsing template:", err)
		ErrorRenderPage(w, http.StatusInternalServerError, "500: Internal Server Error")
		return
	}

	if err := tmpl.Execute(w, pageData); err != nil {
		log.Println("Error rendering template:", err)
		ErrorRenderPage(w, http.StatusInternalServerError, "500: Internal Server Error")
	}
}

func ErrorRenderPage(w http.ResponseWriter, statusCode int, errMes string) {
	w.WriteHeader(statusCode)

	tmp, err := template.ParseFiles("templates/error.html")
	if err != nil {
		ErrorRenderPage(w, http.StatusInternalServerError, "Internal server error")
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
		ErrorRenderPage(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}
