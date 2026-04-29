// Package tests provides mock implementations of all repository interfaces
// for use in unit tests. All external dependencies (DB) are replaced with
// in-memory structures so tests run without a database.
package tests

import (
	"context"
	"errors"

	"github.com/gabrieldarezzo/ntd/src/models"
)

// ─── MockCategoryRepository ──────────────────────────────────────────────────

// MockCategoryRepository is an in-memory implementation of interfaces.CategoryRepository.
type MockCategoryRepository struct {
	Categories []models.Category
	Err        error
}

func (m *MockCategoryRepository) FindAll(ctx context.Context) ([]models.Category, error) {
	return m.Categories, m.Err
}

func (m *MockCategoryRepository) FindByName(ctx context.Context, name string) (*models.Category, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	for i, c := range m.Categories {
		if c.Name == name {
			return &m.Categories[i], nil
		}
	}
	return nil, errors.New("category not found")
}

func (m *MockCategoryRepository) FindByID(ctx context.Context, id uint) (*models.Category, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	for i, c := range m.Categories {
		if c.ID == id {
			return &m.Categories[i], nil
		}
	}
	return nil, errors.New("category not found")
}

// ─── MockUserRepository ──────────────────────────────────────────────────────

// MockUserRepository is an in-memory implementation of interfaces.UserRepository.
type MockUserRepository struct {
	Users               []models.User
	SubscribedUsers     []models.User
	Err                 error
	CreateErr           error
	FirstOrCreateCalled bool
}

func (m *MockUserRepository) FindAll(ctx context.Context) ([]models.User, error) {
	return m.Users, m.Err
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	for i, u := range m.Users {
		if u.ID == id {
			return &m.Users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	for i, u := range m.Users {
		if u.Email == email {
			return &m.Users[i], nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) FindBySubscribedCategory(ctx context.Context, categoryID uint) ([]models.User, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.SubscribedUsers, nil
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	return m.CreateErr
}

func (m *MockUserRepository) FirstOrCreate(ctx context.Context, user *models.User, conditions interface{}) error {
	m.FirstOrCreateCalled = true
	return m.CreateErr
}

// ─── MockMessageRepository ───────────────────────────────────────────────────

// MockMessageRepository is an in-memory implementation of interfaces.MessageRepository.
type MockMessageRepository struct {
	Messages  []models.Message
	Err       error
	CreateErr error
	Created   *models.Message
}

func (m *MockMessageRepository) Create(ctx context.Context, message *models.Message) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	message.ID = uint(len(m.Messages) + 1)
	m.Messages = append(m.Messages, *message)
	m.Created = message
	return nil
}

func (m *MockMessageRepository) FindAll(ctx context.Context) ([]models.Message, error) {
	return m.Messages, m.Err
}

func (m *MockMessageRepository) FindByID(ctx context.Context, id uint) (*models.Message, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	for i, msg := range m.Messages {
		if msg.ID == id {
			return &m.Messages[i], nil
		}
	}
	return nil, errors.New("message not found")
}

// ─── MockNotificationLogRepository ──────────────────────────────────────────

// MockNotificationLogRepository is an in-memory implementation of interfaces.NotificationLogRepository.
type MockNotificationLogRepository struct {
	Logs      []models.NotificationLog
	Err       error
	CreateErr error
}

func (m *MockNotificationLogRepository) Create(ctx context.Context, log *models.NotificationLog) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	log.ID = uint(len(m.Logs) + 1)
	m.Logs = append(m.Logs, *log)
	return nil
}

func (m *MockNotificationLogRepository) FindAll(ctx context.Context) ([]models.NotificationLog, error) {
	return m.Logs, m.Err
}

func (m *MockNotificationLogRepository) FindByUserID(ctx context.Context, userID uint) ([]models.NotificationLog, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	var result []models.NotificationLog
	for _, l := range m.Logs {
		if l.UserID == userID {
			result = append(result, l)
		}
	}
	return result, nil
}

func (m *MockNotificationLogRepository) FindByMessageID(ctx context.Context, messageID uint) ([]models.NotificationLog, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	var result []models.NotificationLog
	for _, l := range m.Logs {
		if l.MessageID == messageID {
			result = append(result, l)
		}
	}
	return result, nil
}

func (m *MockNotificationLogRepository) FindPaginated(ctx context.Context, limit, offset int) ([]models.NotificationLog, int64, error) {
	if m.Err != nil {
		return nil, 0, m.Err
	}
	total := int64(len(m.Logs))
	end := offset + limit
	if end > len(m.Logs) {
		end = len(m.Logs)
	}
	if offset >= len(m.Logs) {
		return []models.NotificationLog{}, total, nil
	}
	return m.Logs[offset:end], total, nil
}
