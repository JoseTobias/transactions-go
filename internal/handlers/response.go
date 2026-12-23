package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

func WriteJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	body, err := json.Marshal(data)
	if err != nil {
		slog.Error("Failed to encode response", "error", err)

		status = http.StatusInternalServerError

		body, _ = json.Marshal(domain.ErrorResponse{
			Error: domain.ErrorDetail{
				Code:    "INTERNAL_SERVER_ERROR",
				Message: "Internal server error",
			},
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if _, err := w.Write(append(body, '\n')); err != nil {
		slog.Error("Failed to write response", "error", err)
	}
}
