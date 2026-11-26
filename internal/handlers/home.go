package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"time"

	API "FastRacker/internal/API"
	"FastRacker/internal/API/models"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	artists, err := API.GetArtists()
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}

	relations, err := API.GetRelations()
	if err != nil {
		log.Printf("Erreur GetRelations: %v", err)
		ErrorHandler(w, r, http.StatusInternalServerError)
		return
	}

	relationsByArtistID := make(map[int]models.Relation, len(relations))
	for _, relation := range relations {
		relationsByArtistID[relation.ID] = relation
	}

	artistCards := make([]models.ArtistCardData, 0, len(artists))
	for _, artist := range artists {
		relation, ok := relationsByArtistID[artist.ID]
		if !ok {
			log.Printf("Aucune relation trouvée pour l'artiste %d", artist.ID)
			ErrorHandler(w, r, http.StatusInternalServerError)
			return
		}

		latestConcert, err := latestConcertDate(relation)
		if err != nil {
			log.Printf("Erreur de date pour l'artiste %d: %v", artist.ID, err)
			ErrorHandler(w, r, http.StatusInternalServerError)
			return
		}

		artistCards = append(artistCards, models.ArtistCardData{
			Artist:        artist,
			LatestConcert: latestConcert,
		})
	}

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

	err = tmpl.ExecuteTemplate(w, "layout", artistCards)
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError)
	}
}

func latestConcertDate(relation models.Relation) (string, error) {
	var latest time.Time

	for location, dates := range relation.DatesLocations {
		for _, dateText := range dates {
			date, err := time.Parse("02-01-2006", dateText)
			if err != nil {
				return "", fmt.Errorf("date %q for location %q: %w", dateText, location, err)
			}
			if date.After(latest) {
				latest = date
			}
		}
	}

	if latest.IsZero() {
		return "", nil
	}

	return latest.Format("2006-01-02"), nil
}

/*HomeHandler gère la route racine ("/").
 Il vérifie si le chemin est exact,
 récupère la liste des artistes via l'API,
charge le design global (layout.html) combiné avec la page d'accueil (index.html),
 puis injecte les données (artists)*/
