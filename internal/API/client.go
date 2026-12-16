package API

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"FastRacker/internal/API/models"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// GetArtists récupère la liste des artistes depuis l'API externe en toute sécurité
func GetArtists() ([]models.Artist, error) {
	resp, err := httpClient.Get("https://groupietrackers.01edu.ai/api/artists")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("API response status: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(destination); err != nil {
		return err
	}
	return nil
}

// GetArtists retrieves the artist collection.
func GetArtists() ([]models.Artist, error) {
	var artists []models.Artist
	if err := getJSON("/artists", &artists); err != nil {
		return nil, err
	}
	return artists, nil
}

func GetLocations() (models.LocationIndex, error) {
	var locations models.LocationIndex
	err := getJSON("/locations", &locations)
	return locations, err
}

func GetDates() (models.DateIndex, error) {
	var dates models.DateIndex
	err := getJSON("/dates", &dates)
	return dates, err
}

func GetRelations() (models.RelationIndex, error) {
	var relations models.RelationIndex
	err := getJSON("/relation", &relations)
	return relations, err
}
