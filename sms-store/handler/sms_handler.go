package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/sms/sms-store/service"
)

// SmsHandler handles all HTTP requests
type SmsHandler struct {
	smsService *service.SmsService
}

// NewSmsHandler creates handler with service
func NewSmsHandler(smsService *service.SmsService) *SmsHandler {
	return &SmsHandler{smsService: smsService}
}

// RegisterRoutes sets up all HTTP routes
func (h *SmsHandler) RegisterRoutes(mux *http.ServeMux) {
	// PS requires: GET /v1/user/{User_id}/messages
	mux.HandleFunc("/v1/user/", h.handleUserMessages)
	log.Println(">>> [HTTP] Routes registered successfully")
}

// handleUserMessages handles GET /v1/user/{user_id}/messages
func (h *SmsHandler) handleUserMessages(w http.ResponseWriter, r *http.Request) {

	// Only allow GET method
	if r.Method != http.MethodGet {
		log.Printf(">>> [HTTP] Method not allowed: %s", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract userId from URL
	// URL: /v1/user/{user_id}/messages
	// Split: ["", "v1", "user", "{user_id}", "messages"]
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 5 || parts[4] != "messages" {
		log.Printf(">>> [HTTP] Invalid path: %s", r.URL.Path)
		http.Error(w,
			"Invalid path. Use /v1/user/{userId}/messages",
			http.StatusBadRequest)
		return
	}

	userID := parts[3]
	if userID == "" {
		http.Error(w, "userId cannot be empty", http.StatusBadRequest)
		return
	}

	log.Printf(">>> [HTTP] Getting messages for userId: %s", userID)

	// Get history from service layer
	records, err := h.smsService.GetHistory(userID)
	if err != nil {
		log.Printf(">>> [HTTP] Error getting history: %v", err)
		http.Error(w,
			"Failed to fetch records",
			http.StatusInternalServerError)
		return
	}

	// Set response header
	w.Header().Set("Content-Type", "application/json")

	// Return empty array if no records found
	// Instead of null which could cause issues!
	if records == nil || len(records) == 0 {
		log.Printf(">>> [HTTP] No records found for userId: %s", userID)
		json.NewEncoder(w).Encode([]interface{}{})
		return
	}

	// Encode and return records as JSON
	if err := json.NewEncoder(w).Encode(records); err != nil {
		log.Printf(">>> [HTTP] Error encoding response: %v", err)
		http.Error(w,
			"Failed to encode response",
			http.StatusInternalServerError)
		return
	}

	log.Printf(">>> [HTTP] Returned %d records for userId: %s",
		len(records), userID)
}
