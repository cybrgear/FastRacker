package search

import (
	"testing"

	"FastRacker/internal/API/models"
)

func TestSuggestionsUsesCaseInsensitiveMatchAndTypes(t *testing.T) {
	artists := []models.Artist{{
		ID: 1, Name: "Phil Collins", Members: []string{"Phil Collins"}, CreationDate: 1982, FirstAlbum: "16-02-1981",
	}}
	suggestions := Suggestions("PHIL", artists, map[int][]string{1: {"london_england"}})
	if len(suggestions) != 2 && len(suggestions) != 3 {
		t.Fatalf("expected at least 2 suggestions, got %d", len(suggestions))
	}
	types := map[string]bool{}
	for _, suggestion := range suggestions {
		types[suggestion.Type] = true
	}
	if !types["artiste/groupe"] || !types["membre"] {
		t.Fatalf("missing required suggestion types: %#v", types)
	}
}

func TestSuggestionsFormatsConcertLocationLabels(t *testing.T) {
	artists := []models.Artist{{ID: 1}}
	locations := map[int][]string{1: {"north_carolina-usa", "los_angeles-usa"}}

	suggestions := Suggestions("usa", artists, locations)
	if len(suggestions) != 2 {
		t.Fatalf("expected 2 location suggestions, got %d", len(suggestions))
	}
	if suggestions[0].Label != "north carolina usa" || suggestions[1].Label != "los angeles usa" {
		t.Fatalf("unexpected location labels: %#v", suggestions)
	}

	suggestions = Suggestions("north carolina", artists, locations)
	if len(suggestions) != 1 || suggestions[0].Label != "north carolina usa" {
		t.Fatalf("expected a space-separated location query to match, got %#v", suggestions)
	}
}
