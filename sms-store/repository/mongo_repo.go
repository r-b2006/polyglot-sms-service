package repository

import (
	"context"
	"log"
	"time"

	"github.com/sms/sms-store/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// SmsRepository handles all the MongoDB operations
type SmsRepository struct {
	collection *mongo.Collection
}

// NewSmsRepository creates repository with MongoDB connection
func NewSmsRepository(client *mongo.Client, dbName string) *SmsRepository {
	collection := client.Database(dbName).Collection("sms_records")
	log.Println(">>> [MONGO] Repository initialized successfully")
	return &SmsRepository{collection: collection}
}

// Save stores SMS record in MongoDB
// Called when Kafka event arrives from Java!
func (r *SmsRepository) Save(record *model.SmsRecord) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection.InsertOne(ctx, record)
	if err != nil {
		log.Printf(">>> [MONGO] Error saving record: %v", err)
		return err
	}

	log.Printf(">>> [MONGO] Record saved for userId: %s", record.UserID)
	return nil
}

// FindByUserID fetches ALL SMS records for a specific user
// Called when client requests SMS history!
func (r *SmsRepository) FindByUserID(userID string) ([]model.SmsRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Filter by userId
	filter := bson.M{"user_id": userID}

	// Sort newest first
	opts := options.Find().SetSort(bson.M{"timestamp": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		log.Printf(">>> [MONGO] Error finding records: %v", err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var records []model.SmsRecord
	if err = cursor.All(ctx, &records); err != nil {
		log.Printf(">>> [MONGO] Error reading cursor: %v", err)
		return nil, err
	}

	log.Printf(">>> [MONGO] Found %d records for userId: %s",
		len(records), userID)
	return records, nil
}
