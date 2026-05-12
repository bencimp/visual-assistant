package handlers

import (
	"encoding/json"
	"net/http"

	"visual-assistant/internal/store"
)

type Handler struct {
	store     *store.Store
	uploadDir string
}

func New(s *store.Store, uploadDir string) *Handler {
	return &Handler{store: s, uploadDir: uploadDir}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
