package store

import "testing"

func TestFallbackStoreLoadsAllCollections(t *testing.T) {
	store := &Store{ttl: 10}
	store.loadFallback()
	artists, locations, dates, relations := store.Data()
	if len(artists) == 0 || len(locations.Index) == 0 || len(dates.Index) == 0 || len(relations.Index) == 0 {
		t.Fatalf("fallback collections are incomplete")
	}
	artist, ok := store.Artist(1)
	if !ok || artist.Name == "" || len(artist.Locations) == 0 {
		t.Fatalf("fallback artist view is incomplete")
	}
}
