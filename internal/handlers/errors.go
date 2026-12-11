package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, status int) {
	messages := map[int]string{
		http.StatusBadRequest:          "Votre demande est invalide.",
		http.StatusNotFound:            "Cette page n’existe pas.",
		http.StatusMethodNotAllowed:    "Cette méthode n’est pas autorisée.",
		http.StatusInternalServerError: "Une erreur inattendue est survenue.",
	}
	message := messages[status]
	if message == "" {
		message = "Une erreur est survenue."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles(
		filepath.Join("web", "templates", "layout.html"),
		filepath.Join("web", "templates", "error.html"),
	)
	if err != nil {
		http.Error(w, message, status)
		return
	}
	data := struct {
		Status  int
		Message string
	}{status, message}
	_ = tmpl.ExecuteTemplate(w, "layout", data)
}
