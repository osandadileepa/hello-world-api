package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloWorldHandler(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedBody   string
	}{
		{"Valid A-M: Alice", "?name=Alice", http.StatusOK, `{"message":"Hello Alice"}`},
		{"Valid A-M: mike", "?name=mike", http.StatusOK, `{"message":"Hello mike"}`},
		{"Valid A-M: Mark", "?name=Mark", http.StatusOK, `{"message":"Hello Mark"}`},
		{"Invalid N-Z: Zane", "?name=Zane", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Invalid N-Z: nancy", "?name=nancy", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Missing name", "", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Empty name", "?name=", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Whitespace name", "?name=%20%20%20", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Number first char", "?name=123abc", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Special char", "?name=!bob", http.StatusBadRequest, `{"error":"Invalid Input"}`},
		{"Unicode name", "?name=Álice", http.StatusBadRequest, `{"error":"Invalid Input"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hello-world"+tt.query, nil)
			w := httptest.NewRecorder()

			HelloWorldHandler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			var bodyMap map[string]string
			err := json.NewDecoder(w.Body).Decode(&bodyMap)
			if err != nil {
				return
			}

			expectedMap := map[string]string{}
			errUn := json.Unmarshal([]byte(tt.expectedBody), &expectedMap)
			if errUn != nil {
				return
			}

			if bodyMap["message"] != expectedMap["message"] || bodyMap["error"] != expectedMap["error"] {
				t.Errorf("expected body %s, got %s", tt.expectedBody, w.Body.String())
			}
		})
	}
}
