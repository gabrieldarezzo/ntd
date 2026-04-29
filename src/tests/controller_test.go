package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gabrieldarezzo/ntd/src/controllers"
	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/models"
)

// ─── MockMessageService ───────────────────────────────────────────────────────

// MockMessageService is an in-memory implementation of interfaces.MessageService.
type MockMessageService struct {
	SendMessageErr error
	Logs           []models.NotificationLog
	LogsErr        error
	Total          int64
}

func (m *MockMessageService) SendMessage(ctx context.Context, dto dtos.SendMessageDTO) error {
	return m.SendMessageErr
}

func (m *MockMessageService) GetAllLogs(ctx context.Context) ([]models.NotificationLog, error) {
	return m.Logs, m.LogsErr
}

func (m *MockMessageService) GetLogsPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error) {
	return m.Logs, m.Total, m.LogsErr
}

// ─── CategoryController tests ─────────────────────────────────────────────────

// TestCategoryController_GetCategories verifies GET /categories returns 200 and a JSON array.
func TestCategoryController_GetCategories(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{
			{ID: 1, Name: "Sports"},
			{ID: 2, Name: "Finance"},
		},
	}
	ctrl := controllers.NewCategoryController(catRepo)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rr := httptest.NewRecorder()

	ctrl.GetCategories(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var result []dtos.CategoryDTO
	if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 categories, got %d", len(result))
	}
	if result[0].Name != "Sports" {
		t.Errorf("expected first category 'Sports', got %q", result[0].Name)
	}
}

// ─── MessageController tests ──────────────────────────────────────────────────

// TestMessageController_SendMessage_InvalidJSON verifies that malformed JSON returns 400.
func TestMessageController_SendMessage_InvalidJSON(t *testing.T) {
	svc := &MockMessageService{}
	ctrl := controllers.NewMessageController(svc)

	req := httptest.NewRequest(http.MethodPost, "/messages", strings.NewReader("not-json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	ctrl.SendMessage(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

// TestMessageController_SendMessage_EmptyBody verifies that a missing body returns 422.
func TestMessageController_SendMessage_EmptyBody(t *testing.T) {
	svc := &MockMessageService{}
	ctrl := controllers.NewMessageController(svc)

	payload := map[string]string{"category_name": "Sports", "body": ""}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	ctrl.SendMessage(rr, req)

	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", rr.Code)
	}
}

// TestMessageController_SendMessage_Success verifies that a valid payload returns 201.
func TestMessageController_SendMessage_Success(t *testing.T) {
	svc := &MockMessageService{}
	ctrl := controllers.NewMessageController(svc)

	payload := map[string]string{"category_name": "Sports", "body": "Big game tonight!"}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	ctrl.SendMessage(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var result map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result["status"] != "ok" {
		t.Errorf("expected status 'ok', got %q", result["status"])
	}
}

// ─── LogController tests ──────────────────────────────────────────────────────

// TestLogController_GetLogs verifies GET /logs?limit=10&offset=0 returns 200 and paginated shape.
func TestLogController_GetLogs(t *testing.T) {
	svc := &MockMessageService{
		Logs: []models.NotificationLog{
			{ID: 1, Channel: "email", Status: "sent"},
		},
		Total: 1,
	}
	ctrl := controllers.NewLogController(svc)

	req := httptest.NewRequest(http.MethodGet, "/logs?limit=10&offset=0", nil)
	rr := httptest.NewRecorder()

	ctrl.GetLogs(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if _, ok := result["items"]; !ok {
		t.Error("expected 'items' key in response")
	}
	if _, ok := result["total"]; !ok {
		t.Error("expected 'total' key in response")
	}
	if _, ok := result["limit"]; !ok {
		t.Error("expected 'limit' key in response")
	}
	if _, ok := result["offset"]; !ok {
		t.Error("expected 'offset' key in response")
	}

	total, ok := result["total"].(float64)
	if !ok || total != 1 {
		t.Errorf("expected total=1, got %v", result["total"])
	}
}
