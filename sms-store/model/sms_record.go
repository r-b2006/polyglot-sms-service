package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// SmsRecord is stored in MongoDB
// stored in mongodb in this format...
type SmsRecord struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      string        `bson:"user_id"       json:"userId"`
	PhoneNumber string        `bson:"phone_number"  json:"phoneNumber"`
	Message     string        `bson:"message"       json:"message"`
	Status      string        `bson:"status"        json:"status"`
	Timestamp   time.Time     `bson:"timestamp"     json:"timestamp"`
}

// SmsEvent matches exactly what Java sends to Kafka
type SmsEvent struct {
	UserID      string `json:"userId"`
	PhoneNumber string `json:"phoneNumber"`
	Message     string `json:"message"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
}
