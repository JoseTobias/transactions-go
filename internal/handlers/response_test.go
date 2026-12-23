package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

func TestWriteJSON(t *testing.T) {
	tests := []struct {
		name          string
		data          any
		wantCode      int
		wantErrorCode string
		wantMessage   string
	}{
		{
			name:     "serializes response successfully",
			data:     map[string]int{"id": 1},
			wantCode: http.StatusCreated,
		},
		{
			name:          "serialization failure",
			data:          make(chan int),
			wantCode:      http.StatusInternalServerError,
			wantErrorCode: "INTERNAL_SERVER_ERROR",
			wantMessage:   "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			WriteJSON(rec, http.StatusCreated, tt.data)

			if rec.Code != tt.wantCode {
				t.Fatalf(
					"expected status %d, got %d",
					tt.wantCode,
					rec.Code,
				)
			}

			contentType := rec.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("expected application/json, got %q", contentType)
			}

			body := rec.Body.Bytes()

			if !json.Valid(body) {
				t.Fatalf("expected valid JSON, got %q", body)
			}

			if tt.wantErrorCode != "" {
				var response domain.ErrorResponse

				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatalf("failed to decode error response: %v", err)
				}

				if response.Error.Code != tt.wantErrorCode {
					t.Errorf(
						"expected error code %q, got %q",
						tt.wantErrorCode,
						response.Error.Code,
					)
				}

				if response.Error.Message != tt.wantMessage {
					t.Errorf(
						"expected message %q, got %q",
						tt.wantMessage,
						response.Error.Message,
					)
				}

				return
			}

			var response map[string]int

			if err := json.Unmarshal(body, &response); err != nil {
				t.Fatalf("failed to decode success response: %v", err)
			}

			if len(response) != 1 {
				t.Errorf("expected one response field, got %d", len(response))
			}

			if response["id"] != 1 {
				t.Errorf("expected ID 1, got %d", response["id"])
			}
		})
	}
}
