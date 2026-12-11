package geocode

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Point struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Address string  `json:"address"`
}

type Cache struct {
	mu      sync.RWMutex
	values  map[string]Point
	client  *http.Client
	ordered chan struct{}
	last    time.Time
}

func NewCache() *Cache {
	return &Cache{
		values:  make(map[string]Point),
		client:  &http.Client{Timeout: 8 * time.Second},
		ordered: make(chan struct{}, 1),
	}
}

func NormalizeAddress(address string) string {
	address = strings.ReplaceAll(address, "_", " ")
	address = strings.Join(strings.Fields(address), " ")
	return address
}

func (c *Cache) Resolve(address string) (Point, error) {
	address = NormalizeAddress(address)
	key := strings.ToLower(address)
	c.mu.RLock()
	if point, ok := c.values[key]; ok {
		c.mu.RUnlock()
		return point, nil
	}
	c.mu.RUnlock()

	// Best-effort Nominatim rate limiting: at most one request per second.
	c.ordered <- struct{}{}
	defer func() {
		<-c.ordered
	}()
	if elapsed := time.Since(c.last); elapsed < time.Second {
		time.Sleep(time.Second - elapsed)
	}
	c.last = time.Now()

	endpoint := "https://nominatim.openstreetmap.org/search?" + url.Values{
		"q":      {address},
		"format": {"json"},
		"limit":  {"1"},
	}.Encode()
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return Point{}, err
	}
	req.Header.Set("User-Agent", "FastRacker-Groupie-Tracker/1.0")
	resp, err := c.client.Do(req)
	if err != nil {
		return Point{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Point{}, fmt.Errorf("geocoding status: %s", resp.Status)
	}
	var results []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return Point{}, err
	}
	if len(results) == 0 {
		return Point{}, fmt.Errorf("address not found")
	}
	lat, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return Point{}, err
	}
	lon, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return Point{}, err
	}
	point := Point{Lat: lat, Lon: lon, Address: address}
	c.mu.Lock()
	c.values[key] = point
	c.mu.Unlock()
	return point, nil
}
