package search

import (
	"strings"

	"FastRacker/internal/API/models"
)

type Suggestion struct {
	Label string `json:"label"`
	Type  string `json:"type"`
	ID    int    `json:"id,omitempty"`
}

func Suggestions(query string, artists []models.Artist, locations map[int][]string) []Suggestion {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []Suggestion{}
	}
	result := make([]Suggestion, 0)
	seen := make(map[string]bool)
	add := func(label, kind string, id int) {
		key := strings.ToLower(kind + "|" + label)
		if !seen[key] {
			seen[key] = true
			result = append(result, Suggestion{Label: label, Type: kind, ID: id})
		}
	}
	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			add(artist.Name, "artiste/groupe", artist.ID)
		}
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				add(member, "membre", artist.ID)
			}
		}
		if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			add(artist.FirstAlbum, "premier album", artist.ID)
		}
		if strings.Contains(strings.ToLower(stringInt(artist.CreationDate)), query) {
			add(stringInt(artist.CreationDate), "date de création", artist.ID)
		}
		for _, location := range locations[artist.ID] {
			label := formatLocationLabel(location)
			if strings.Contains(strings.ToLower(location), query) || strings.Contains(strings.ToLower(label), query) {
				add(label, "lieu de concert", artist.ID)
			}
		}
		if len(result) >= 12 {
			break
		}
	}
	return result
}

func formatLocationLabel(location string) string {
	return strings.NewReplacer("_", " ", "-", " ").Replace(location)
}

func stringInt(value int) string {
	if value == 0 {
		return ""
	}
	const digits = "0123456789"
	if value < 0 {
		return "-" + stringInt(-value)
	}
	buf := make([]byte, 0, 10)
	for value > 0 {
		buf = append(buf, digits[value%10])
		value /= 10
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
