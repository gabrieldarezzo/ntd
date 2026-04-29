package tests

import (
	"testing"

	"github.com/gabrieldarezzo/ntd/src/dtos"
)

// TestSendMessageDTO_Valid verifies that a fully populated DTO passes validation.
func TestSendMessageDTO_Valid(t *testing.T) {
	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: "Big game tonight!"}
	if msg := dto.Validate(); msg != "" {
		t.Errorf("expected no validation error, got: %q", msg)
	}
}

// TestSendMessageDTO_EmptyBody verifies that an empty body fails validation.
func TestSendMessageDTO_EmptyBody(t *testing.T) {
	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: ""}
	if msg := dto.Validate(); msg == "" {
		t.Error("expected validation error for empty body, got empty string")
	}
}

// TestSendMessageDTO_EmptyCategory verifies that an empty category name fails validation.
func TestSendMessageDTO_EmptyCategory(t *testing.T) {
	dto := dtos.SendMessageDTO{CategoryName: "", Body: "Hello"}
	if msg := dto.Validate(); msg == "" {
		t.Error("expected validation error for empty category, got empty string")
	}
}

// TestSendMessageDTO_BothEmpty verifies that both fields empty triggers the body error first.
func TestSendMessageDTO_BothEmpty(t *testing.T) {
	dto := dtos.SendMessageDTO{CategoryName: "", Body: ""}
	msg := dto.Validate()
	if msg == "" {
		t.Error("expected a validation error when both fields are empty")
	}
}

// TestSendMessageDTO_WhitespaceBody tests that whitespace-only body is rejected after trim.
func TestSendMessageDTO_WhitespaceBody(t *testing.T) {
	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: "   "}
	if msg := dto.Validate(); msg == "" {
		t.Error("expected validation error for whitespace-only body, got empty string")
	}
}

// TestSendMessageDTO_MaxBodyLength verifies that a body exceeding MaxBodyLength fails validation.
func TestSendMessageDTO_MaxBodyLength(t *testing.T) {
	longBody := make([]byte, dtos.MaxBodyLength+1)
	for i := range longBody {
		longBody[i] = 'a'
	}
	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: string(longBody)}
	if msg := dto.Validate(); msg == "" {
		t.Error("expected validation error for body exceeding max length")
	}
}

// TestSendMessageDTO_ExactMaxBodyLength verifies that a body at exactly MaxBodyLength passes.
func TestSendMessageDTO_ExactMaxBodyLength(t *testing.T) {
	exactBody := make([]byte, dtos.MaxBodyLength)
	for i := range exactBody {
		exactBody[i] = 'a'
	}
	dto := dtos.SendMessageDTO{CategoryName: "Sports", Body: string(exactBody)}
	if msg := dto.Validate(); msg != "" {
		t.Errorf("expected no validation error for body at max length, got: %q", msg)
	}
}
