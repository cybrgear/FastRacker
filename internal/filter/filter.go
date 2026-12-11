package filter

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"FastRacker/internal/API/models"
)

func Artists(r *http.Request, artists []models.Artist, locations map[int][]string) []models.Artist {
	creationFrom, creationTo := intRange(r, "creation")
	membersFrom, membersTo := intRange(r, "members")
	albumFrom, albumTo := albumRange(r)
	selectedLocations := splitLocations(r.URL.Query().Get("locations"))

	result := make([]models.Artist, 0)
	for _, artist := range artists {
		if inIntRange(artist.CreationDate, creationFrom, creationTo) &&
			inIntRange(len(artist.Members), membersFrom, membersTo) &&
			inAlbumRange(artist.FirstAlbum, albumFrom, albumTo) &&
			locationMatches(locations[artist.ID], selectedLocations) {
			result = append(result, artist)
		}
	}
	return result
}

func intRange(r *http.Request, prefix string) (int, int) {
	from, _ := strconv.Atoi(r.URL.Query().Get(prefix + "_from"))
	to, _ := strconv.Atoi(r.URL.Query().Get(prefix + "_to"))
	return from, to
}

func albumRange(r *http.Request) (time.Time, time.Time) {
	from, _ := time.Parse("02-01-2006", r.URL.Query().Get("album_from"))
	to, _ := time.Parse("02-01-2006", r.URL.Query().Get("album_to"))
	return from, to
}

func inIntRange(value, from, to int) bool {
	if from > 0 && value < from {
		return false
	}
	if to > 0 && value > to {
		return false
	}
	return true
}

func inAlbumRange(value string, from, to time.Time) bool {
	if from.IsZero() && to.IsZero() {
		return true
	}
	album, err := time.Parse("02-01-2006", value)
	if err != nil {
		return false
	}
	if !from.IsZero() && album.Before(from) {
		return false
	}
	if !to.IsZero() && album.After(to) {
		return false
	}
	return true
}

func splitLocations(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if normalized := normalize(part); normalized != "" {
			result = append(result, normalized)
		}
	}
	return result
}

func locationMatches(available, selected []string) bool {
	if len(selected) == 0 {
		return true
	}
	for _, wanted := range selected {
		for _, location := range available {
			if strings.Contains(normalize(location), wanted) {
				return true
			}
		}
	}
	return false
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer("_", " ", "-", " ").Replace(value)
	return strings.Join(strings.Fields(value), " ")
}
