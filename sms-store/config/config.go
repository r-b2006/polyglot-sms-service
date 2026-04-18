package config

import "os"

type Config struct {
	MongoURI    string
	MongoDB     string
	KafkaBroker string
	KafkaTopic  string
	KafkaGroup  string
	ServerPort  string
}

func Load() *Config {
	return &Config{
		//key, default value
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:     getEnv("MONGO_DB", "smsdb"),
		KafkaBroker: getEnv("KAFKA_BROKER", "localhost:9092"),
		KafkaTopic:  getEnv("KAFKA_TOPIC", "sms-events"),
		KafkaGroup:  getEnv("KAFKA_GROUP", "sms-store-group"),
		ServerPort:  getEnv("SERVER_PORT", "8081"),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
