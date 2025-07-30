package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"groupie-tracker/data"
)

const (
	ArtistsURL   = "https://groupietrackers.herokuapp.com/api/artists"
	LocationsURL = "https://groupietrackers.herokuapp.com/api/locations"
	DatesURL     = "https://groupietrackers.herokuapp.com/api/dates"
	RelationURL  = "https://groupietrackers.herokuapp.com/api/relation"
)

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

func fetchData(url string, value any) error {
	resp, err := httpClient.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, value)
}

func FetchArtist() ([]data.Artists, error) {
	var artists []data.Artists
	err := fetchData(ArtistsURL, &artists)
	if err != nil {
		return nil, fmt.Errorf("error fetching artists: %w", err)
	}

	return artists, nil
}

func FetchLocation() ([]data.Location, error) {
	var wrapper struct {
		Index []data.Location `json:"index"`
	}
	err := fetchData(LocationsURL, &wrapper)
	if err != nil {
		return nil, fmt.Errorf("error fetching artists: %w", err)
	}

	return wrapper.Index, nil
}

func FetchDate() ([]data.Date, error) {
	var wrapper struct {
		Index []data.Date `json:"index"`
	}
	err := fetchData(DatesURL, &wrapper)
	if err != nil {
		return nil, fmt.Errorf("error fetching artists: %w", err)
	}

	return wrapper.Index, nil
}

func FetchRelation() ([]data.Relation, error) {
	var wrapper struct {
		Index []data.Relation `json:"index"`
	}
	err := fetchData(RelationURL, &wrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch relations: %w", err)
	}
	return wrapper.Index, nil
}
