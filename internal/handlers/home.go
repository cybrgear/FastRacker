package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"

	"FastRacker/internal/filter"
	"FastRacker/internal/store"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	if err := store.Default.Load(); err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}
	artists, locationIndex, _, _ := store.Default.Data()
	locationMap := make(map[int][]string)
	for _, item := range locationIndex.Index {
		locationMap[item.ID] = item.Locations
	}
	filtered := filter.Artists(r, artists, locationMap)

	// Chemins des templates (Layout + Index)
	tmplFiles := []string{
		filepath.Join("web", "templates", "layout.html"),
		filepath.Join("web", "templates", "index.html"),
	}

	tmpl, err := template.ParseFiles(tmplFiles...)
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", filtered)
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
	}
}
