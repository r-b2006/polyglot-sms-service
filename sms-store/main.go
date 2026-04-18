package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sms/sms-store/config"
	"github.com/sms/sms-store/handler"
	"github.com/sms/sms-store/kafka"
	"github.com/sms/sms-store/repository"
	"github.com/sms/sms-store/service"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	// STEP 1: Load all configuration
	cfg := config.Load()
	log.Println(">>> [MAIN] Configuration loaded successfully")
	log.Printf(">>> [MAIN] Kafka broker: %s topic: %s",
		cfg.KafkaBroker, cfg.KafkaTopic)
	log.Printf(">>> [MAIN] MongoDB URI: %s DB: %s",
		cfg.MongoURI, cfg.MongoDB)

	// STEP 2: Connect to MongoDB
	mongoClient, err := mongo.Connect(
		options.Client().ApplyURI(cfg.MongoURI),
	)
	if err != nil {
		log.Fatalf(">>> [MAIN] Failed to connect to MongoDB: %v", err)
	}

	// STEP 3: Verify MongoDB connection works
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		log.Fatalf(">>> [MAIN] MongoDB ping failed: %v", err)
	}
	log.Println(">>> [MAIN] Connected to MongoDB successfully!")

	// STEP 4: Wire up all dependencies
	// Repository needs MongoDB client
	// Service needs Repository
	// Handler needs Service
	// Consumer needs Service
	repo := repository.NewSmsRepository(mongoClient, cfg.MongoDB)
	smsService := service.NewSmsService(repo)
	smsHandler := handler.NewSmsHandler(smsService)

	// STEP 5: Create Kafka consumer
	consumer := kafka.NewSmsConsumer(
		cfg.KafkaBroker,
		cfg.KafkaTopic,
		cfg.KafkaGroup,
		smsService,
	)

	// STEP 6: Start Kafka consumer in BACKGROUND
	// It runs forever listening for Java events!
	// "go" keyword = runs in background goroutine
	ctx, cancel := context.WithCancel(context.Background())
	go consumer.Start(ctx)
	log.Println(">>> [MAIN] Kafka consumer started in background")

	// STEP 7: Setup HTTP routes
	mux := http.NewServeMux()
	smsHandler.RegisterRoutes(mux)

	// STEP 8: Handle graceful shutdown
	// When you press Ctrl+C app shuts down cleanly!
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println(">>> [MAIN] Shutdown signal received...")
		log.Println(">>> [MAIN] Stopping Kafka consumer...")
		cancel()
		consumer.Close()
		log.Println(">>> [MAIN] Disconnecting from MongoDB...")
		mongoClient.Disconnect(context.Background())
		log.Println(">>> [MAIN] Shutdown complete!")
		os.Exit(0)
	}()

	// STEP 9: Start HTTP server
	// Listens for client requests on port 8081
	// GET /v1/user/{userId}/messages
	log.Printf(">>> [MAIN] SMS Store service running on port %s",
		cfg.ServerPort)
	log.Println(">>> [MAIN] Ready to receive requests!")

	if err := http.ListenAndServe(":"+cfg.ServerPort, mux); err != nil {
		log.Fatalf(">>> [MAIN] HTTP server failed: %v", err)
	}
}
