package kafka

import (
	"context"
	"encoding/json"
	"log"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/sms/sms-store/model"
	"github.com/sms/sms-store/service"
)

// SmsConsumer listens to Kafka topic
type SmsConsumer struct {
	reader     *kafkago.Reader
	smsService *service.SmsService
}

// NewSmsConsumer creates Kafka consumer
func NewSmsConsumer(broker, topic, groupID string,
	smsService *service.SmsService) *SmsConsumer {

	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:  []string{broker},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	log.Printf(">>> [KAFKA] Consumer created for topic: %s group: %s",
		topic, groupID)
	return &SmsConsumer{
		reader:     reader,
		smsService: smsService,
	}
}

// Start begins listening for Kafka messages forever!
func (c *SmsConsumer) Start(ctx context.Context) {
	log.Println(">>> [KAFKA] Consumer started, waiting for messages from Java...")

	for {
		// ReadMessage BLOCKS until Java sends something!
		// When Java publishes SMS event, we receive it here!
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			// Check if app is shutting down
			if ctx.Err() != nil {
				log.Println(">>> [KAFKA] Consumer stopped gracefully")
				return
			}
			log.Printf(">>> [KAFKA] Error reading message: %v", err)
			continue
		}

		log.Printf(">>> [KAFKA] Received message from Java service: %s",
			string(msg.Value))

		// Parse JSON message from Java into SmsEvent struct
		var event model.SmsEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf(">>> [KAFKA] Failed to parse event: %v", err)
			continue // skip bad message, don't crash!
		}

		log.Printf(">>> [KAFKA] Processing event - userId: %s status: %s",
			event.UserID, event.Status)

		// Save to MongoDB via service
		if err := c.smsService.SaveFromEvent(&event); err != nil {
			log.Printf(">>> [KAFKA] Failed to save to MongoDB: %v", err)
			continue
		}

		log.Printf(">>> [KAFKA] Successfully processed and stored SMS for userId: %s",
			event.UserID)
	}
}

// Close cleanly shuts down Kafka consumer
func (c *SmsConsumer) Close() error {
	log.Println(">>> [KAFKA] Closing consumer connection...")
	return c.reader.Close()
}
