package controllers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/interfaces"
	"github.com/gabrieldarezzo/ntd/src/models"
)

const (
	defaultLimit = 50
	defaultOffset = 0
	maxLimit     = 200
)

// LogController handles HTTP requests for the notification log API.
// Single Responsibility: only handles HTTP concerns for log retrieval.
// Dependency Inversion: depends on the MessageService interface.
type LogController struct {
	messageService interfaces.MessageService
}

// NewLogController creates a LogController with the message service injected.
func NewLogController(messageService interfaces.MessageService) *LogController {
	return &LogController{messageService: messageService}
}

// GetLogs handles GET /logs — returns paginated notification logs as JSON.
// Query params: limit (default 50, max 200), offset (default 0).
func (c *LogController) GetLogs(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	offset := defaultOffset

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	// Clamp limit silently.
	if limit > maxLimit {
		limit = maxLimit
	}

	logs, total, err := c.messageService.GetLogsPaginated(r.Context(), limit, offset)
	if err != nil {
		slog.Error("failed to fetch logs", "err", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	dtoList := toLogDTOs(logs)

	response := map[string]interface{}{
		"items":  dtoList,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("JSON encode error for logs", "err", err)
	}
}

// toLogDTOs maps a slice of NotificationLog models to NotificationLogDTOs.
func toLogDTOs(logs []models.NotificationLog) []dtos.NotificationLogDTO {
	result := make([]dtos.NotificationLogDTO, 0, len(logs))
	for _, l := range logs {
		sentAt := l.SentAt
		if sentAt.IsZero() {
			sentAt = time.Now().UTC()
		}
		dto := dtos.NotificationLogDTO{
			ID:           l.ID,
			MessageID:    l.MessageID,
			MessageBody:  l.Message.Body,
			Category:     l.Message.Category.Name,
			UserID:       l.UserID,
			UserName:     l.User.Name,
			Channel:      l.Channel,
			Status:       l.Status,
			ErrorMessage: l.ErrorMessage,
			Attempts:     l.Attempts,
			SentAt:       sentAt,
		}
		result = append(result, dto)
	}
	return result
}
