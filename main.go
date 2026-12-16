package main

import (
	"log"
	"net/http"

	"FastRacker/internal/handlers"
	"FastRacker/internal/middleware"
)

func main() {
	// Configuration du routeur et des fichiers statiques (CSS, JS, Images)
	mux := http.NewServeMux()

	// Servir les fichiers CSS/JS/Images
	fileServer := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Routes principales
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artist", handlers.ArtistHandler)
	mux.HandleFunc("/api/search", handlers.SearchHandler)
	mux.HandleFunc("/api/filter", handlers.FilterHandler)
	mux.HandleFunc("/api/geo", handlers.GeoHandler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Démarrage du serveur avec gestion robuste
	port := ":8080"
	log.Printf("Serveur démarré sur http://localhost%s\n", port)
	handler := middleware.Recover(middleware.Logging(mux))
	err := http.ListenAndServe(port, handler)
	if err != nil {
		log.Fatalf("Erreur critique du serveur : %v", err)
	}
}
