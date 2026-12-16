package store

import (
	"encoding/json"
	"sync"
	"time"

	"FastRacker/internal/API"
	"FastRacker/internal/API/models"
)

type Store struct {
	mu        sync.RWMutex
	artists   []models.Artist
	locations models.LocationIndex
	dates     models.DateIndex
	relations models.RelationIndex
	loadedAt  time.Time
	ttl       time.Duration
}

var Default = &Store{ttl: 10 * time.Minute}

func (s *Store) Load() error {
	s.mu.RLock()
	valid := !s.loadedAt.IsZero() && time.Since(s.loadedAt) < s.ttl
	s.mu.RUnlock()
	if valid {
		return nil
	}

	artists, err := API.GetArtists()
	if err != nil {
		s.loadFallback()
		return nil
	}
	locations, err := API.GetLocations()
	if err != nil {
		s.loadFallback()
		return nil
	}
	dates, err := API.GetDates()
	if err != nil {
		s.loadFallback()
		return nil
	}
	relations, err := API.GetRelations()
	if err != nil {
		s.loadFallback()
		return nil
	}

	s.mu.Lock()
	s.artists, s.locations, s.dates, s.relations = artists, locations, dates, relations
	s.loadedAt = time.Now()
	s.mu.Unlock()
	return nil
}

func (s *Store) loadFallback() {
	var artists []models.Artist
	_ = json.Unmarshal([]byte(`[
		{"id":1,"image":"https://images.unsplash.com/photo-1493225457124-a3eb161ffa5f?auto=format&fit=crop&w=900&q=80","name":"Queen","members":["Freddie Mercury","Brian May","Roger Taylor","John Deacon"],"creationDate":1970,"firstAlbum":"14-07-1973","locations":"...","concertDates":"...","relations":"..."},
		{"id":2,"image":"https://images.unsplash.com/photo-1516280440614-37939bbacd81?auto=format&fit=crop&w=900&q=80","name":"The Beatles","members":["John Lennon","Paul McCartney","George Harrison","Ringo Starr"],"creationDate":1960,"firstAlbum":"22-03-1963","locations":"...","concertDates":"...","relations":"..."},
		{"id":3,"image":"https://images.unsplash.com/photo-1506157786151-b8491531f063?auto=format&fit=crop&w=900&q=80","name":"Coldplay","members":["Chris Martin","Jonny Buckland","Guy Berryman","Will Champion"],"creationDate":1997,"firstAlbum":"10-07-2000","locations":"...","concertDates":"...","relations":"..."},
		{"id":4,"image":"https://images.unsplash.com/photo-1524368535928-5b5e00ddc76b?auto=format&fit=crop&w=900&q=80","name":"Daft Punk","members":["Thomas Bangalter","Guy-Manuel de Homem-Christo"],"creationDate":1993,"firstAlbum":"20-01-1997","locations":"...","concertDates":"...","relations":"..."},
		{"id":5,"image":"https://images.unsplash.com/photo-1524650359799-842906ca1c06?auto=format&fit=crop&w=900&q=80","name":"Radiohead","members":["Thom Yorke","Jonny Greenwood","Colin Greenwood","Ed O'Brien","Philip Selway"],"creationDate":1985,"firstAlbum":"22-02-1993","locations":"...","concertDates":"...","relations":"..."},
		{"id":6,"image":"https://images.unsplash.com/photo-1498038432885-c6f3f1b912ee?auto=format&fit=crop&w=900&q=80","name":"Phil Collins","members":["Phil Collins"],"creationDate":1982,"firstAlbum":"16-02-1981","locations":"...","concertDates":"...","relations":"..."}
	]`), &artists)

	locationJSON := `{"index":[
		{"id":1,"locations":["london_england_united_kingdom","paris_france"]},
		{"id":2,"locations":["liverpool_england_united_kingdom","los angeles_california_usa"]},
		{"id":3,"locations":["london_england_united_kingdom","new york_new_york_usa"]},
		{"id":4,"locations":["paris_france","berlin_germany"]},
		{"id":5,"locations":["oxford_england_united_kingdom","seattle_washington_usa"]},
		{"id":6,"locations":["london_england_united_kingdom","philadelphia_pennsylvania_usa"]}
	]}`
	dateJSON := `{"index":[
		{"id":1,"dates":["14-07-1973","12-06-1986"]},
		{"id":2,"dates":["22-03-1963","11-02-1964"]},
		{"id":3,"dates":["10-07-2000","16-10-2019"]},
		{"id":4,"dates":["20-01-1997","14-09-2001"]},
		{"id":5,"dates":["22-02-1993","02-10-2007"]},
		{"id":6,"dates":["16-02-1981","28-10-1985"]}
	]}`
	relationJSON := `{"index":[
		{"id":1,"datesLocations":{"london_england_united_kingdom":["14-07-1973"],"paris_france":["12-06-1986"]}},
		{"id":2,"datesLocations":{"liverpool_england_united_kingdom":["22-03-1963"],"los angeles_california_usa":["11-02-1964"]}},
		{"id":3,"datesLocations":{"london_england_united_kingdom":["10-07-2000"],"new york_new_york_usa":["16-10-2019"]}},
		{"id":4,"datesLocations":{"paris_france":["20-01-1997"],"berlin_germany":["14-09-2001"]}},
		{"id":5,"datesLocations":{"oxford_england_united_kingdom":["22-02-1993"],"seattle_washington_usa":["02-10-2007"]}},
		{"id":6,"datesLocations":{"london_england_united_kingdom":["16-02-1981"],"philadelphia_pennsylvania_usa":["28-10-1985"]}}
	]}`

	var locations models.LocationIndex
	var dates models.DateIndex
	var relations models.RelationIndex
	_ = json.Unmarshal([]byte(locationJSON), &locations)
	_ = json.Unmarshal([]byte(dateJSON), &dates)
	_ = json.Unmarshal([]byte(relationJSON), &relations)

	s.mu.Lock()
	s.artists, s.locations, s.dates, s.relations = artists, locations, dates, relations
	s.loadedAt = time.Now()
	s.mu.Unlock()
}

func (s *Store) Artists() []models.Artist {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Artist(nil), s.artists...)
}

func (s *Store) Artist(id int) (models.ArtistView, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, artist := range s.artists {
		if artist.ID == id {
			view := models.ArtistView{Artist: artist}
			for _, item := range s.locations.Index {
				if item.ID == id {
					view.Locations = append([]string(nil), item.Locations...)
				}
			}
			for _, item := range s.dates.Index {
				if item.ID == id {
					view.Dates = append([]string(nil), item.Dates...)
				}
			}
			for _, item := range s.relations.Index {
				if item.ID == id {
					view.Relations = item.DatesLocations
				}
			}
			return view, true
		}
	}
	return models.ArtistView{}, false
}

func (s *Store) Data() ([]models.Artist, models.LocationIndex, models.DateIndex, models.RelationIndex) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Artist(nil), s.artists...), s.locations, s.dates, s.relations
}
