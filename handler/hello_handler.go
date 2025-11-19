package handler

import (
	"encoding/json"
	"net/http"
	"strings"
)

type SuccessResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// HelloWorldHandler handles GET /hello-world?name=...
func HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get and validate name parameter
	name := r.URL.Query().Get("name")
	name = strings.TrimSpace(name)

	if name == "" {
		respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid Input"})
		return
	}

	// Get first rune (handles Unicode correctly)
	first := rune(strings.ToLower(name)[0])

	// A–M (97–109) → success, N–Z (110–122) → error
	if first >= 'a' && first <= 'm' {
		message := "Hello " + name
		respondJSON(w, http.StatusOK, SuccessResponse{Message: message})
	} else if first >= 'n' && first <= 'z' {
		respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid Input"})
	} else {
		// Non-alphabetic first character is also invalid
		respondJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Invalid Input"})
	}
}

// Helper to write JSON responses
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(payload)
	if err != nil {
		return
	}
}
