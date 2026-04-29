package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/gabrieldarezzo/ntd/src/dtos"
	"github.com/gabrieldarezzo/ntd/src/models"
	"github.com/gabrieldarezzo/ntd/src/services"
	"github.com/gabrieldarezzo/ntd/src/services/notification"
)

// newTestMessageService builds a fully wired MessageServiceImpl with mock repos.
func newTestMessageService(
	catRepo *MockCategoryRepository,
	userRepo *MockUserRepository,
	msgRepo *MockMessageRepository,
	logRepo *MockNotificationLogRepository,
) *services.MessageServiceImpl {
	dispatcher := notification.NewNotificationDispatcher()
	notifSvc := services.NewNotificationService(logRepo, dispatcher)
	return services.NewMessageService(msgRepo, userRepo, catRepo, notifSvc)
}

// ─── SendMessage tests ───────────────────────────────────────────────────────

// TestSendMessage_HappyPath verifies that a valid DTO results in a persisted message
// and notification logs for all subscribed users.
func TestSendMessage_HappyPath(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 1, Name: "Sports"}},
	}
	userRepo := &MockUserRepository{
		SubscribedUsers: []models.User{
			{
				ID:       1,
				Name:     "Alice",
				Email:    "alice@example.com",
				Phone:    "+1-555-0101",
				Channels: models.StringSlice{"email", "sms"},
			},
		},
	}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: "Big game tonight!"}
	err := svc.SendMessage(context.Background(), dto)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(msgRepo.Messages) != 1 {
		t.Fatalf("expected 1 message persisted, got %d", len(msgRepo.Messages))
	}
	if msgRepo.Messages[0].Body != dto.Body {
		t.Errorf("expected body %q, got %q", dto.Body, msgRepo.Messages[0].Body)
	}

	// Alice has 2 channels → 2 log entries.
	if len(logRepo.Logs) != 2 {
		t.Errorf("expected 2 notification logs, got %d", len(logRepo.Logs))
	}
}

// TestSendMessage_EmptyBody verifies that an empty body is rejected with a validation error.
func TestSendMessage_EmptyBody(t *testing.T) {
	catRepo := &MockCategoryRepository{}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: ""}
	err := svc.SendMessage(context.Background(), dto)
	if err == nil {
		t.Fatal("expected validation error for empty body, got nil")
	}
	if len(msgRepo.Messages) != 0 {
		t.Errorf("expected 0 messages persisted after validation failure, got %d", len(msgRepo.Messages))
	}
}

// TestSendMessage_EmptyCategoryName verifies that an empty category name is rejected.
func TestSendMessage_EmptyCategoryName(t *testing.T) {
	catRepo := &MockCategoryRepository{}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "", Body: "Test"}
	err := svc.SendMessage(context.Background(), dto)
	if err == nil {
		t.Fatal("expected validation error for empty category, got nil")
	}
}

// TestSendMessage_CategoryNotFound verifies that a non-existent category name returns an error.
func TestSendMessage_CategoryNotFound(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 1, Name: "Sports"}},
	}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Cooking", Body: "Pasta recipe"}
	err := svc.SendMessage(context.Background(), dto)
	if err == nil {
		t.Fatal("expected error for unknown category, got nil")
	}
}

// TestSendMessage_MessagePersistenceFailure verifies that a DB error on Create is propagated.
func TestSendMessage_MessagePersistenceFailure(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 1, Name: "Sports"}},
	}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{CreateErr: errors.New("db error")}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: "Test"}
	err := svc.SendMessage(context.Background(), dto)
	if err == nil {
		t.Fatal("expected error when message create fails, got nil")
	}
}

// TestSendMessage_NoSubscribers verifies that when no users are subscribed,
// the message is still saved but no notifications are sent.
func TestSendMessage_NoSubscribers(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 1, Name: "Finance"}},
	}
	userRepo := &MockUserRepository{SubscribedUsers: []models.User{}}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Finance", Body: "Market update"}
	err := svc.SendMessage(context.Background(), dto)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(msgRepo.Messages) != 1 {
		t.Fatalf("expected 1 message persisted, got %d", len(msgRepo.Messages))
	}
	if len(logRepo.Logs) != 0 {
		t.Errorf("expected 0 notification logs, got %d", len(logRepo.Logs))
	}
}

// TestSendMessage_MultipleSubscribers verifies that all subscribed users are notified.
func TestSendMessage_MultipleSubscribers(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 2, Name: "Movies"}},
	}
	userRepo := &MockUserRepository{
		SubscribedUsers: []models.User{
			{ID: 2, Name: "Bob", Email: "bob@example.com", Phone: "+1-555-0202", Channels: models.StringSlice{"push", "email"}},
			{ID: 3, Name: "Carol", Email: "carol@example.com", Phone: "+1-555-0303", Channels: models.StringSlice{"sms", "push"}},
		},
	}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	dto := dtos.SendMessageDTO{CategoryName: "Movies", Body: "New release!"}
	if err := svc.SendMessage(context.Background(), dto); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Bob: 2 channels, Carol: 2 channels → 4 logs total.
	if len(logRepo.Logs) != 4 {
		t.Errorf("expected 4 notification logs, got %d", len(logRepo.Logs))
	}
}

// ─── GetAllLogs tests ────────────────────────────────────────────────────────

// TestGetAllLogs_Empty verifies that an empty log store returns an empty slice without error.
func TestGetAllLogs_Empty(t *testing.T) {
	catRepo := &MockCategoryRepository{}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	logs, err := svc.GetAllLogs(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(logs) != 0 {
		t.Errorf("expected 0 logs, got %d", len(logs))
	}
}

// TestGetAllLogs_ReturnsAll verifies that all previously created log entries are returned.
func TestGetAllLogs_ReturnsAll(t *testing.T) {
	catRepo := &MockCategoryRepository{
		Categories: []models.Category{{ID: 1, Name: "Sports"}},
	}
	userRepo := &MockUserRepository{
		SubscribedUsers: []models.User{
			{ID: 1, Email: "alice@example.com", Channels: models.StringSlice{"sms"}},
		},
	}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	// Send one message to create one log entry.
	_ = svc.SendMessage(context.Background(), dtos.SendMessageDTO{CategoryName: "Sports", Body: "Test"})

	logs, err := svc.GetAllLogs(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(logs) != 1 {
		t.Errorf("expected 1 log, got %d", len(logs))
	}
}

// TestGetAllLogs_RepositoryError verifies that a repository error is propagated correctly.
func TestGetAllLogs_RepositoryError(t *testing.T) {
	catRepo := &MockCategoryRepository{}
	userRepo := &MockUserRepository{}
	msgRepo := &MockMessageRepository{}
	logRepo := &MockNotificationLogRepository{Err: errors.New("db unavailable")}

	svc := newTestMessageService(catRepo, userRepo, msgRepo, logRepo)

	_, err := svc.GetAllLogs(context.Background())
	if err == nil {
		t.Fatal("expected error from repository, got nil")
	}
}
