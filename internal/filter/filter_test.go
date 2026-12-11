package filter

import (
	"net/http"
	"net/url"
	"testing"

	"FastRacker/internal/API/models"
)

func TestArtistsFiltersCreationMembersAndLocation(t *testing.T) {
	request := &http.Request{URL: &url.URL{RawQuery: "creation_from=1990&members_to=4&locations=washington"}}
	artists := []models.Artist{
		{ID: 1, Name: "Coldplay", CreationDate: 1997, Members: []string{"A", "B", "C", "D"}},
		{ID: 2, Name: "Queen", CreationDate: 1970, Members: []string{"A", "B"}},
	}
	locations := map[int][]string{
		1: {"seattle_washington_usa"},
		2: {"london_england_united_kingdom"},
	}
	result := Artists(request, artists, locations)
	if len(result) != 1 || result[0].ID != 1 {
		t.Fatalf("expected artist 1, got %#v", result)
	}
}
