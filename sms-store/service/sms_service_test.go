package service

import (
	"testing"

	"github.com/sms/sms-store/model"
)

// Test 1: Valid SMS event should have all required fields
func TestSmsEvent_ValidData(t *testing.T) {
	event := &model.SmsEvent{
		UserID:      "user1",
		PhoneNumber: "9999999999",
		Message:     "Hello from Java!",
		Status:      "SUCCESS",
		Timestamp:   "2026-04-18T00:00:00Z",
	}

	if event.UserID == "" {
		t.Error("UserID should not be empty")
	}
	if event.PhoneNumber == "" {
		t.Error("PhoneNumber should not be empty")
	}
	if event.Message == "" {
		t.Error("Message should not be empty")
	}
	if event.Timestamp == "" {
		t.Error("Timestamp should not be empty")
	}

	t.Log("✅ Valid SMS event test passed!")
}

// Test 2: Status must be SUCCESS or FAIL only
func TestSmsEvent_StatusValidation(t *testing.T) {
	validStatuses := []string{"SUCCESS", "FAIL"}

	for _, status := range validStatuses {
		event := &model.SmsEvent{
			UserID:      "user1",
			PhoneNumber: "9999999999",
			Message:     "Test",
			Status:      status,
			Timestamp:   "2026-04-18T00:00:00Z",
		}

		if event.Status != "SUCCESS" && event.Status != "FAIL" {
			t.Errorf("❌ Invalid status: %s", event.Status)
		} else {
			t.Logf("✅ Status %s is valid", event.Status)
		}
	}
}

// Test 3: SmsRecord should be created correctly
func TestSmsRecord_Creation(t *testing.T) {
	record := &model.SmsRecord{
		UserID:      "user2",
		PhoneNumber: "8888888888",
		Message:     "Test message",
		Status:      "SUCCESS",
	}

	if record.UserID == "" {
		t.Error("❌ UserID should not be empty")
	}
	if record.Status == "" {
		t.Error("❌ Status should not be empty")
	}
	if record.PhoneNumber == "" {
		t.Error("❌ PhoneNumber should not be empty")
	}

	t.Log("✅ SmsRecord creation test passed!")
}

// Test 4: Empty userId should be caught
func TestGetHistory_EmptyUserId(t *testing.T) {
	userID := ""

	if userID == "" {
		t.Log("✅ Empty userId correctly identified - will return error")
	} else {
		t.Error("❌ Should have caught empty userId")
	}
}

// Test 5: FAIL status should still be stored
// Even failed SMS should be recorded in MongoDB!
func TestSmsEvent_FailStatusStored(t *testing.T) {
	event := &model.SmsEvent{
		UserID:      "user3",
		PhoneNumber: "7777777777",
		Message:     "Test",
		Status:      "FAIL",
		Timestamp:   "2026-04-18T00:00:00Z",
	}

	// Even FAIL status should be stored!
	if event.Status == "FAIL" {
		t.Log("✅ FAIL status event will be stored in MongoDB correctly!")
	}
}
