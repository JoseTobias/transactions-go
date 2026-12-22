package transaction

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type mockService struct {
	createCalls int

	createFn func(
		context.Context,
		int64,
		domain.OperationType,
		string,
	) (*domain.Transaction, error)
}

func (m *mockService) Create(
	ctx context.Context,
	accountID int64,
	operationType domain.OperationType,
	amount string,
) (*domain.Transaction, error) {
	m.createCalls++

	return m.createFn(ctx, accountID, operationType, amount)
}

func TestHandler_Create(t *testing.T) {
	eventDate := time.Date(
		2026, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	tests := []struct {
		name              string
		body              string
		wantAccountID     int64
		wantOperationType domain.OperationType
		wantInputAmount   string
		serviceAmount     domain.Money
		wantAmount        string
	}{
		{
			name:              "normal purchase",
			body:              `{"account_id":1,"operation_type_id":1,"amount":123.45}`,
			wantAccountID:     1,
			wantOperationType: domain.NormalPurchase,
			wantInputAmount:   "123.45",
			serviceAmount:     -12345,
			wantAmount:        "-123.45",
		},
		{
			name:              "purchase with installments",
			body:              `{"account_id":2,"operation_type_id":2,"amount":50.00}`,
			wantAccountID:     2,
			wantOperationType: domain.PurchaseWithInstallments,
			wantInputAmount:   "50.00",
			serviceAmount:     -5000,
			wantAmount:        "-50.00",
		},
		{
			name:              "withdrawal",
			body:              `{"account_id":3,"operation_type_id":3,"amount":0.29}`,
			wantAccountID:     3,
			wantOperationType: domain.Withdrawal,
			wantInputAmount:   "0.29",
			serviceAmount:     -29,
			wantAmount:        "-0.29",
		},
		{
			name:              "credit voucher",
			body:              `{"account_id":4,"operation_type_id":4,"amount":100.10}`,
			wantAccountID:     4,
			wantOperationType: domain.CreditVoucher,
			wantInputAmount:   "100.10",
			serviceAmount:     10010,
			wantAmount:        "100.10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/transactions",
				strings.NewReader(tt.body),
			)

			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			service := &mockService{
				createFn: func(
					ctx context.Context,
					accountID int64,
					operationType domain.OperationType,
					amount string,
				) (*domain.Transaction, error) {
					if ctx != req.Context() {
						t.Error("expected request context")
					}

					if accountID != tt.wantAccountID {
						t.Errorf(
							"expected account ID %d, got %d",
							tt.wantAccountID,
							accountID,
						)
					}

					if operationType != tt.wantOperationType {
						t.Errorf(
							"expected operation type %d, got %d",
							tt.wantOperationType,
							operationType,
						)
					}

					if amount != tt.wantInputAmount {
						t.Errorf(
							"expected amount %q, got %q",
							tt.wantInputAmount,
							amount,
						)
					}

					return &domain.Transaction{
						ID:              10,
						AccountID:       accountID,
						OperationTypeID: operationType,
						Amount:          tt.serviceAmount,
						EventDate:       eventDate,
					}, nil
				},
			}

			handler := New(service)

			handler.Create(rec, req)

			if service.createCalls != 1 {
				t.Errorf(
					"expected 1 create call, got %d",
					service.createCalls,
				)
			}

			if rec.Code != http.StatusCreated {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusCreated,
					rec.Code,
				)
			}

			if rec.Header().Get("Content-Type") != "application/json" {
				t.Errorf(
					"unexpected content type: %q",
					rec.Header().Get("Content-Type"),
				)
			}

			var response struct {
				TransactionID   int64                `json:"transaction_id"`
				AccountID       int64                `json:"account_id"`
				OperationTypeID domain.OperationType `json:"operation_type_id"`
				Amount          json.RawMessage      `json:"amount"`
				EventDate       time.Time            `json:"event_date"`
			}

			err := json.Unmarshal(rec.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.TransactionID != 10 {
				t.Errorf(
					"expected transaction ID 10, got %d",
					response.TransactionID,
				)
			}

			if response.AccountID != tt.wantAccountID {
				t.Errorf(
					"expected account ID %d, got %d",
					tt.wantAccountID,
					response.AccountID,
				)
			}

			if response.OperationTypeID != tt.wantOperationType {
				t.Errorf(
					"expected operation type %d, got %d",
					tt.wantOperationType,
					response.OperationTypeID,
				)
			}

			if string(response.Amount) != tt.wantAmount {
				t.Errorf(
					"expected amount %s, got %s",
					tt.wantAmount,
					response.Amount,
				)
			}

			if !response.EventDate.Equal(eventDate) {
				t.Errorf(
					"expected event date %v, got %v",
					eventDate,
					response.EventDate,
				)
			}
		})
	}
}

func TestHandler_CreateErrors(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	tests := []struct {
		name            string
		body            string
		serviceError    error
		wantCode        int
		wantErrorCode   string
		wantMessage     string
		wantCreateCalls int
	}{
		{
			name:            "empty body",
			body:            "",
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Invalid request body",
			wantCreateCalls: 0,
		},
		{
			name:            "malformed JSON",
			body:            `{"account_id":`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Invalid request body",
			wantCreateCalls: 0,
		},
		{
			name:            "null body",
			body:            `null`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Invalid request body",
			wantCreateCalls: 0,
		},
		{
			name:            "multiple JSON objects",
			body:            `{"account_id":1} {"account_id":2}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Invalid request body",
			wantCreateCalls: 0,
		},
		{
			name:            "unknown field",
			body:            `{"account_id":1,"unknown":true}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Invalid request body",
			wantCreateCalls: 0,
		},
		{
			name:            "amount as string",
			body:            `{"account_id":1,"operation_type_id":1,"amount":"100.50"}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Amount must be a number",
			wantCreateCalls: 0,
		},
		{
			name:            "null amount",
			body:            `{"account_id":1,"operation_type_id":1,"amount":null}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Amount must be a number",
			wantCreateCalls: 0,
		},
		{
			name:            "boolean amount",
			body:            `{"account_id":1,"operation_type_id":1,"amount":true}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantMessage:     "Amount must be a number",
			wantCreateCalls: 0,
		},
		{
			name:            "request body too large",
			body:            `{"amount":"` + strings.Repeat("1", 1<<20) + `"}`,
			wantCode:        http.StatusRequestEntityTooLarge,
			wantErrorCode:   "REQUEST_BODY_TOO_LARGE",
			wantMessage:     "Request body exceeds the allowed size",
			wantCreateCalls: 0,
		},
		{
			name:            "invalid account ID",
			body:            `{"account_id":0,"operation_type_id":1,"amount":100}`,
			serviceError:    domain.ErrInvalidAccountID,
			wantCode:        http.StatusUnprocessableEntity,
			wantErrorCode:   "INVALID_ACCOUNT_ID",
			wantMessage:     "Invalid account ID",
			wantCreateCalls: 1,
		},
		{
			name:            "invalid operation type",
			body:            `{"account_id":1,"operation_type_id":99,"amount":100}`,
			serviceError:    domain.ErrInvalidOperationType,
			wantCode:        http.StatusUnprocessableEntity,
			wantErrorCode:   "INVALID_OPERATION_TYPE",
			wantMessage:     "Invalid operation type",
			wantCreateCalls: 1,
		},
		{
			name:            "invalid amount",
			body:            `{"account_id":1,"operation_type_id":1,"amount":100.999}`,
			serviceError:    domain.ErrInvalidAmount,
			wantCode:        http.StatusUnprocessableEntity,
			wantErrorCode:   "INVALID_AMOUNT",
			wantMessage:     "Amount must be positive and have at most two decimal places",
			wantCreateCalls: 1,
		},
		{
			name:            "missing amount",
			body:            `{"account_id":1,"operation_type_id":1}`,
			serviceError:    domain.ErrInvalidAmount,
			wantCode:        http.StatusUnprocessableEntity,
			wantErrorCode:   "INVALID_AMOUNT",
			wantMessage:     "Amount must be positive and have at most two decimal places",
			wantCreateCalls: 1,
		},
		{
			name:            "account not found",
			body:            `{"account_id":999,"operation_type_id":1,"amount":100}`,
			serviceError:    domain.ErrAccountNotFound,
			wantCode:        http.StatusNotFound,
			wantErrorCode:   "ACCOUNT_NOT_FOUND",
			wantMessage:     "Account not found",
			wantCreateCalls: 1,
		},
		{
			name:            "unexpected error",
			body:            `{"account_id":1,"operation_type_id":1,"amount":100}`,
			serviceError:    errDatabaseUnavailable,
			wantCode:        http.StatusInternalServerError,
			wantErrorCode:   "INTERNAL_SERVER_ERROR",
			wantMessage:     "Internal server error",
			wantCreateCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/transactions",
				strings.NewReader(tt.body),
			)

			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			service := &mockService{
				createFn: func(
					_ context.Context,
					_ int64,
					_ domain.OperationType,
					_ string,
				) (*domain.Transaction, error) {
					if tt.wantCreateCalls == 0 {
						t.Fatal("unexpected call to service.Create")
					}

					return nil, tt.serviceError
				},
			}

			handler := New(service)

			handler.Create(rec, req)

			if service.createCalls != tt.wantCreateCalls {
				t.Errorf(
					"expected %d create calls, got %d",
					tt.wantCreateCalls,
					service.createCalls,
				)
			}

			if rec.Code != tt.wantCode {
				t.Fatalf(
					"expected status %d, got %d",
					tt.wantCode,
					rec.Code,
				)
			}

			if rec.Header().Get("Content-Type") != "application/json" {
				t.Errorf(
					"unexpected content type: %q",
					rec.Header().Get("Content-Type"),
				)
			}

			var response domain.ErrorResponse

			err := json.Unmarshal(rec.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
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
		})
	}
}
