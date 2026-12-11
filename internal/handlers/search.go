package handlers

import (
	"encoding/json"
	"net/http"

	"FastRacker/internal/search"
	"FastRacker/internal/store"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(search.Suggestions(r.URL.Query().Get("q"), artists, locationMap))
}
