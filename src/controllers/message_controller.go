package controllers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	apperrors "github.com/gabrieldarezzo/ntd/src/errors"
	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/interfaces"
)

// MessageController handles HTTP requests for message submission.
// Single Responsibility: HTTP concerns only; delegates all logic to services.
// Dependency Inversion: depends on the MessageService interface.
type MessageController struct {
	messageService interfaces.MessageService
}

func NewMessageController(messageService interfaces.MessageService) *MessageController {
	return &MessageController{messageService: messageService}
}

// SendMessage handles POST /messages — accepts JSON, dispatches notifications, returns JSON.
func (c *MessageController) SendMessage(w http.ResponseWriter, r *http.Request) {
	var dto dtos.SendMessageDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	dto.Sanitize()
	if validationErr := dto.Validate(); validationErr != "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": validationErr})
		return
	}

	if err := c.messageService.SendMessage(r.Context(), dto); err != nil {
		slog.Error("SendMessage error", "err", err)
		if errors.Is(err, apperrors.ErrCategoryNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "category not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("writeJSON encode error", "err", err)
	}
}
