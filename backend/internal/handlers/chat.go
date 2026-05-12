package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"visual-assistant/internal/ai"
)

type chatRequest struct {
	Message string `json:"message"`
}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	imageID := chi.URLParam(r, "imageID")

	ok, err := h.store.ImageExists(imageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "image not found")
		return
	}

	msgs, err := h.store.GetMessages(imageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	writeJSON(w, map[string]any{"image_id": imageID, "messages": msgs})
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	imageID := chi.URLParam(r, "imageID")

	ok, err := h.store.ImageExists(imageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "image not found")
		return
	}

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	if err := h.store.AppendMessage(imageID, "user", req.Message); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	response := ai.Generate(imageID, req.Message)

	if err := h.store.AppendMessage(imageID, "assistant", response); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	writeJSON(w, map[string]string{"image_id": imageID, "response": response})
}

func (h *Handler) ChatStream(w http.ResponseWriter, r *http.Request) {
	imageID := chi.URLParam(r, "imageID")

	ok, err := h.store.ImageExists(imageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "image not found")
		return
	}

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	if err := h.store.AppendMessage(imageID, "user", req.Message); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	var full strings.Builder
	for chunk := range ai.GenerateStream(r.Context(), imageID, req.Message) {
		full.WriteString(chunk)
		data, _ := json.Marshal(map[string]string{"chunk": chunk})
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()

	h.store.AppendMessage(imageID, "assistant", strings.TrimSpace(full.String()))
}
