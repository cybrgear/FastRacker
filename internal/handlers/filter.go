package handlers

import (
	"encoding/json"
	"net/http"

	artistFilter "FastRacker/internal/filter"
	"FastRacker/internal/store"
)

func FilterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}
	if err := store.Default.Load(); err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}
	artists, locations, _, _ := store.Default.Data()
	locationMap := make(map[int][]string)
	for _, item := range locations.Index {
		locationMap[item.ID] = item.Locations
	}
	filtered := artistFilter.Artists(r, artists, locationMap)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(filtered)
}
