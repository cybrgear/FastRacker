package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"FastRacker/internal/geocode"
	"FastRacker/internal/store"
)

var geoCache = geocode.NewCache()

type geoResult struct {
	Address string        `json:"address"`
	Point   geocode.Point `json:"point"`
}

func GeoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		ErrorHandler(w, r, http.StatusBadRequest)
		return
	}
	if err := store.Default.Load(); err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}
	artist, ok := store.Default.Artist(id)
	if !ok {
		ErrorHandler(w, r, http.StatusNotFound)
		return
	}
	results := make([]geoResult, 0, len(artist.Locations))
	for _, location := range artist.Locations {
		point, err := geoCache.Resolve(location)
		if err == nil {
			results = append(results, geoResult{Address: location, Point: point})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
