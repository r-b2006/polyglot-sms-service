package service

import (
	"log"
	"time"

	"github.com/sms/sms-store/model"
	"github.com/sms/sms-store/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// SmsService contains all the BUSINESS LOGIC for processing SMS events and fetching history
type SmsService struct {
	repo *repository.SmsRepository
}

// NewSmsService creates SmsService with repository
func NewSmsService(repo *repository.SmsRepository) *SmsService {
	return &SmsService{repo: repo}
}

// SaveFromEvent converts Kafka event to DB record and saves
func (s *SmsService) SaveFromEvent(event *model.SmsEvent) error {
	log.Printf(">>> [SERVICE] Processing SMS event for userId: %s status: %s",
		event.UserID, event.Status)

	// Parse timestamp from Java
	t, err := time.Parse(time.RFC3339Nano, event.Timestamp)
	if err != nil {
		log.Printf(">>> [SERVICE] Could not parse timestamp, using now: %v", err)
		t = time.Now()
	}

	// Convert SmsEvent → SmsRecord(defined in sms_record.go file)
	record := &model.SmsRecord{
		ID:          bson.NewObjectID(),
		UserID:      event.UserID,
		PhoneNumber: event.PhoneNumber,
		Message:     event.Message,
		Status:      event.Status,
		Timestamp:   t,
	}

	if err := s.repo.Save(record); err != nil {
		log.Printf(">>> [SERVICE] Failed to save record: %v", err)
		return err
	}

	log.Printf(">>> [SERVICE] Successfully saved SMS for userId: %s",
		event.UserID)
	return nil
}

// GetHistory returns all SMS messages for a user
// Called for GET /v1/user/{userId}/messages
func (s *SmsService) GetHistory(userID string) ([]model.SmsRecord, error) {
	log.Printf(">>> [SERVICE] Fetching history for userId: %s", userID)

	if userID == "" {
		log.Println(">>> [SERVICE] Error: userId cannot be empty")
		return nil, nil
	}

	records, err := s.repo.FindByUserID(userID)
	if err != nil {
		log.Printf(">>> [SERVICE] Error fetching history: %v", err)
		return nil, err
	}

	log.Printf(">>> [SERVICE] Found %d messages for userId: %s",
		len(records), userID)
	return records, nil
}
