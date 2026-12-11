package models

type ArtistView struct {
	Artist
	Locations []string
	Dates     []string
	Relations map[string][]string
}
