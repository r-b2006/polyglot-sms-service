# Polyglot Distributed SMS Service

## Overview

A distributed SMS notification system refactored from a monolithic service into two separate microservices communicating via Apache Kafka:

- **SMS Sender Service** - Written in Java/Spring Boot (Port 8080)
- **SMS Store Service** - Written in GoLang (Port 8081)

---

## Architecture

```
Client
  |
  | 1. POST /v1/sms/send
  v
+------------------+
|   SMS Service    |
|     (Java)       |
|   Port: 8080     |
+------------------+
  |       |        |
  | 2.    | 3.     | 4.
  | Check | Send   | Publish
  | Block | SMS to | Event to
  | List  | 3P     | Kafka
  v       v        v
+-------+ +--------+ +-----------+
| Redis | | Mock   | |   Kafka   |
| Block | | Vendor | | topic:    |
| List  | | SUCC/  | | sms-events|
+-------+ | FAIL   | +-----------+
          +--------+       |
                           | 5. Listen
                           | SMS Event
                           v
                  +------------------+
                  |   SMS Store      |
                  |    (GoLang)      |
                  |   Port: 8081     |
                  +------------------+
                           |
                           | 6. Store
                           | SMS Event
                           v
                      +---------+
                      | MongoDB |
                      +---------+

Client
  |
  | 7. GET /v1/user/{userId}/messages
  v
+------------------+
|   SMS Store      |
|    (GoLang)      |
|   Port: 8081     |
+------------------+
  |
  | 8. Fetch Records
  v
+---------+
| MongoDB |
+---------+
```

---

## Tech Stack

| Component      | Technology                |
| -------------- | ------------------------- |
| SMS Sender     | Java 25 + Spring Boot 3.5 |
| SMS Store      | GoLang 1.26               |
| Message Queue  | Apache Kafka              |
| Block List     | Redis 7.2                 |
| Persistence    | MongoDB 7.0               |
| Infrastructure | Docker                    |

---

## Data Flow

### SMS Sending Flow:

```
Step 1: Client calls Java SMS Sender API
        POST /v1/sms/send
        {
          "userId": "user1",
          "phoneNumber": "9999999999",
          "message": "Hello!"
        }
              |
              v
Step 2: Java service checks Redis block list
        - If user IS blocked:
          Return 403 BLOCKED immediately
          Stop here, do NOT call vendor
        - If user is NOT blocked:
          Continue to Step 3
              |
              v
Step 3: Java service calls 3rd Party Vendor API
        (Mocked in this exercise since 3P unavailable)
        Mock vendor randomly returns:
        SUCCESS (80% of the time)
        FAIL    (20% of the time)
              |
              v
Step 4: Java service publishes SMS Event
        to Kafka topic "sms-events"
        Event contains:
        {
          "userId": "user1",
          "phoneNumber": "9999999999",
          "message": "Hello!",
          "status": "SUCCESS or FAIL",
          "timestamp": "2026-04-18T10:23:39Z"
        }
              |
              v
Step 5: GoLang service receives SMS Event
        from Kafka topic "sms-events"
        GoLang service:
        - Parses the JSON event
        - Converts to MongoDB record
        - Stores record in MongoDB
        - Acknowledges the Kafka event
              |
              v
Step 6: Java service returns final response
        to client AFTER pushing to Kafka
        {
          "status": "SUCCESS",
          "message": "SMS sent successfully"
        }
```

### SMS History Retrieval Flow:

```
Step 1: Client calls GoLang SMS Store API
        GET /v1/user/{userId}/messages
              |
              v
Step 2: GoLang service queries MongoDB
        - Filter: all records where userId matches
        - Sort: newest messages first
              |
              v
Step 3: Returns JSON array of all SMS records
        for that specific userId
```

### Block List Flow:

```
Step 1: Admin adds user to Redis block list
        docker exec -it redis redis-cli
        SET blocked:userId true
              |
              v
Step 2: When blocked user tries to send SMS
        Java checks Redis:
        "Does key blocked:userId exist?"
        YES: user is blocked!
              |
              v
Step 3: Returns 403 BLOCKED response immediately
        WITHOUT calling vendor or Kafka
        {
          "status": "BLOCKED",
          "message": "User is blocked from sending SMS"
        }
```

---

## Prerequisites

Make sure you have these installed:

| Tool           | Version | Download                                       |
| -------------- | ------- | ---------------------------------------------- |
| Docker Desktop | Latest  | https://www.docker.com/products/docker-desktop |
| Java           | 25      | https://adoptium.net                           |
| Maven          | 3.9+    | https://maven.apache.org                       |
| Go             | 1.26+   | https://go.dev/dl                              |

---

## Project Structure

```
polyglot-sms-service/
├── docker-compose.yml
├── README.md
├── sms-sender/
│   ├── pom.xml
│   └── src/
│       ├── main/
│       │   ├── java/com/sms/sms_sender/
│       │   │   ├── controller/
│       │   │   │   └── SmsController.java
│       │   │   ├── service/
│       │   │   │   └── SmsService.java
│       │   │   ├── kafka/
│       │   │   │   ├── SmsKafkaProducer.java
│       │   │   │   └── KafkaConfig.java
│       │   │   ├── redis/
│       │   │   │   └── BlockListService.java
│       │   │   ├── model/
│       │   │   │   ├── SmsRequest.java
│       │   │   │   ├── SmsEvent.java
│       │   │   │   └── SmsResponse.java
│       │   │   ├── mock/
│       │   │   │   └── VendorMockService.java
│       │   │   └── AppConfig.java
│       │   └── resources/
│       │       └── application.properties
│       └── test/
│           └── java/com/sms/sms_sender/
│               └── SmsServiceTest.java
└── sms-store/
    ├── main.go
    ├── go.mod
    ├── go.sum
    ├── config/
    │   └── config.go
    ├── model/
    │   └── sms_record.go
    ├── repository/
    │   └── mongo_repo.go
    ├── service/
    │   ├── sms_service.go
    │   └── sms_service_test.go
    ├── handler/
    │   └── sms_handler.go
    └── kafka/
        └── consumer.go
```

---

## How to Run Locally

### Step 1: Clone the Repository

```bash
git clone https://github.com/r-b2006/polyglot-sms-service.git
cd polyglot-sms-service
```

### Step 2: Start Infrastructure

Start Kafka, Redis, MongoDB and Zookeeper using Docker:

```bash
docker-compose up -d
```

Verify all containers are running:

```bash
docker ps
```

Expected output:

```
kafka        Running    0.0.0.0:9092->9092/tcp
redis        Running    0.0.0.0:6379->6379/tcp
mongodb      Running    0.0.0.0:27017->27017/tcp
zookeeper    Running    0.0.0.0:2181->2181/tcp
```

### Step 3: Start SMS Store Service (GoLang) - Port 8081

Open a new terminal:

```bash
cd sms-store
go run main.go
```

Expected output:

```
>>> [MAIN] Configuration loaded successfully
>>> [MAIN] Kafka broker: localhost:9092 topic: sms-events
>>> [MAIN] MongoDB URI: mongodb://localhost:27017 DB: smsdb
>>> [MAIN] Connected to MongoDB successfully!
>>> [MONGO] Repository initialized successfully
>>> [KAFKA] Consumer created for topic: sms-events
>>> [MAIN] Kafka consumer started in background
>>> [HTTP] Routes registered successfully
>>> [MAIN] SMS Store service running on port 8081
>>> [MAIN] Ready to receive requests!
>>> [KAFKA] Consumer started, waiting for messages from Java...
```

### Step 4: Start SMS Sender Service (Java) - Port 8080

Open another new terminal:

```bash
cd sms-sender
mvn spring-boot:run
```

Expected output:

```
Started SmsSenderApplication in 6.284 seconds
Tomcat started on port 8080
```

---

## API Documentation

### SMS Sender Service (Java) - Port 8080

#### Send SMS

| Field        | Value                             |
| ------------ | --------------------------------- |
| Method       | POST                              |
| URL          | http://localhost:8080/v1/sms/send |
| Content-Type | application/json                  |

**Request Body:**

```json
{
  "userId": "user1",
  "phoneNumber": "9999999999",
  "message": "Hello!"
}
```

**Response - Success (HTTP 200):**

```json
{
  "status": "SUCCESS",
  "message": "SMS sent successfully"
}
```

**Response - Fail (HTTP 200):**

```json
{
  "status": "FAIL",
  "message": "SMS sending failed"
}
```

**Response - Blocked (HTTP 403):**

```json
{
  "status": "BLOCKED",
  "message": "User is blocked from sending SMS"
}
```

**Response - Error (HTTP 500):**

```json
{
  "status": "ERROR",
  "message": "Unexpected error occurred"
}
```

---

### SMS Store Service (GoLang) - Port 8081

#### Get SMS History

| Field  | Value                                           |
| ------ | ----------------------------------------------- |
| Method | GET                                             |
| URL    | http://localhost:8081/v1/user/{userId}/messages |

**Response (HTTP 200):**

```json
[
  {
    "id": "69e35bb1a6f4b583403ee0f8",
    "userId": "user1",
    "phoneNumber": "9999999999",
    "message": "Hello!",
    "status": "SUCCESS",
    "timestamp": "2026-04-18T10:23:39.667Z"
  },
  {
    "id": "69e35bb1a6f4b583403ee0f9",
    "userId": "user1",
    "phoneNumber": "9999999999",
    "message": "Hello again!",
    "status": "FAIL",
    "timestamp": "2026-04-18T10:24:13.784Z"
  }
]
```

**Response - No Records (HTTP 200):**

```json
[]
```

---

## Block / Unblock Users

### Block a user:

```bash
docker exec -it redis redis-cli SET blocked:USER_ID true
```

Example - block user1:

```bash
docker exec -it redis redis-cli SET blocked:user1 true
```

### Unblock a user:

```bash
docker exec -it redis redis-cli DEL blocked:user1
```

### Check if user is blocked:

```bash
docker exec -it redis redis-cli GET blocked:user1
```

---

## Running Tests

### Java Unit Tests

```bash
cd sms-sender
mvn test
```

Expected output:

```
Tests run: 5, Failures: 0, Errors: 0, Skipped: 0
BUILD SUCCESS
```

Tests covered:

- testBlockedUserReturnsBLOCKED
- testSuccessfulSmsSend
- testFailedSmsSend
- testVendorFailureReturnsError
- SmsSenderApplicationTests

### Go Unit Tests

```bash
cd sms-store
go test ./...
```

Expected output:

```
ok    github.com/sms/sms-store/service    1.240s
```

Tests covered:

- TestSmsEvent_ValidData
- TestSmsEvent_StatusValidation
- TestSmsRecord_Creation
- TestGetHistory_EmptyUserId
- TestSmsEvent_FailStatusStored

---

## End-to-End Demonstration

### Step 1: Send SMS (Normal User)

Using Postman or any HTTP client:

```
POST http://localhost:8080/v1/sms/send
Content-Type: application/json

{
  "userId": "user1",
  "phoneNumber": "9999999999",
  "message": "Hello from Postman!"
}
```

Response:

```json
{
  "status": "SUCCESS",
  "message": "SMS sent successfully"
}
```

### Step 2: Check Go Service Logs

After sending SMS, Go service logs show:

```
>>> [KAFKA] Received message from Java service: {"userId":"user1",...}
>>> [KAFKA] Processing event - userId: user1 status: SUCCESS
>>> [SERVICE] Processing SMS event for userId: user1 status: SUCCESS
>>> [MONGO] Record saved for userId: user1
>>> [SERVICE] Successfully saved SMS for userId: user1
>>> [KAFKA] Successfully processed and stored SMS for userId: user1
```

### Step 3: Get SMS History

```
GET http://localhost:8081/v1/user/user1/messages
```

Returns all SMS records stored in MongoDB for user1!

### Step 4: Test Blocked User

First block user1:

```bash
docker exec -it redis redis-cli SET blocked:user1 true
```

Then send SMS with user1:

```
POST http://localhost:8080/v1/sms/send
{
  "userId": "user1",
  "phoneNumber": "9999999999",
  "message": "This should be blocked!"
}
```

Response (HTTP 403):

```json
{
  "status": "BLOCKED",
  "message": "User is blocked from sending SMS"
}
```

---

## Implementation Details

### SMS Sender (Java)

- **Framework**: Spring Boot 3.5
- **Redis**: Block list checking before sending SMS
- **Kafka Producer**: Publishes SMS events to `sms-events` topic
- **RestTemplate**: Synchronous HTTP calls to Go service
- **Mock 3P Vendor**: Returns SUCCESS (80%) or FAIL (20%) randomly
- **Error Handling**: Comprehensive try-catch blocks for vendor, Kafka and Go service calls
- **Logging**: SLF4J Logger throughout all service classes
- **Validation**: Request validation using Jakarta Validation

### SMS Store (GoLang)

- **HTTP Server**: Standard `net/http` package
- **Kafka Consumer**: Listens to `sms-events` topic continuously
- **MongoDB**: Persistent storage of all SMS records
- **Package Structure**: config, model, repository, service, handler, kafka
- **Error Handling**: Idiomatic Go error handling throughout
- **Graceful Shutdown**: Handles SIGINT and SIGTERM signals cleanly

---

## Environment Variables (GoLang Service)

| Variable     | Default                   | Description            |
| ------------ | ------------------------- | ---------------------- |
| MONGO_URI    | mongodb://localhost:27017 | MongoDB connection URI |
| MONGO_DB     | smsdb                     | MongoDB database name  |
| KAFKA_BROKER | localhost:9092            | Kafka broker address   |
| KAFKA_TOPIC  | sms-events                | Kafka topic name       |
| KAFKA_GROUP  | sms-store-group           | Kafka consumer group   |
| SERVER_PORT  | 8081                      | Go HTTP server port    |
