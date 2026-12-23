package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
	accountHandler "github.com/JoseTobias/transactions-go/internal/handlers/account"
	transactionHandler "github.com/JoseTobias/transactions-go/internal/handlers/transaction"
)

type accountServiceStub struct {
	foundID int64
}

func (s *accountServiceStub) Create(
	_ context.Context,
	documentNumber string,
) (*domain.Account, error) {
	return &domain.Account{
		ID:             123,
		DocumentNumber: documentNumber,
	}, nil
}

func (s *accountServiceStub) FindByID(
	_ context.Context,
	id int64,
) (*domain.Account, error) {
	s.foundID = id

	return &domain.Account{
		ID:             id,
		DocumentNumber: "12345678900",
	}, nil
}

type transactionServiceStub struct{}

func (transactionServiceStub) Create(
	_ context.Context,
	accountID int64,
	operationType domain.OperationType,
	_ string,
) (*domain.Transaction, error) {
	return &domain.Transaction{
		ID:              1,
		AccountID:       accountID,
		OperationTypeID: operationType,
	}, nil
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		wantCode int
	}{
		{
			name:     "health check",
			method:   http.MethodGet,
			path:     "/health",
			wantCode: http.StatusOK,
		},
		{
			name:     "create account",
			method:   http.MethodPost,
			path:     "/accounts",
			body:     `{"document_number":"12345678900"}`,
			wantCode: http.StatusCreated,
		},
		{
			name:     "invalid account ID",
			method:   http.MethodGet,
			path:     "/accounts/abc",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "create transaction",
			method:   http.MethodPost,
			path:     "/transactions",
			body:     `{"account_id":123,"operation_type_id":1,"amount":1.23}`,
			wantCode: http.StatusCreated,
		},
		{
			name:     "GET not allowed on accounts",
			method:   http.MethodGet,
			path:     "/accounts",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "DELETE not allowed on account",
			method:   http.MethodDelete,
			path:     "/accounts/1",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "GET not allowed on transactions",
			method:   http.MethodGet,
			path:     "/transactions",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "POST not allowed on health",
			method:   http.MethodPost,
			path:     "/health",
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "unknown route",
			method:   http.MethodGet,
			path:     "/missing",
			wantCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := New(
				accountHandler.New(&accountServiceStub{}),
				transactionHandler.New(transactionServiceStub{}),
			)

			req := httptest.NewRequestWithContext(
				t.Context(),
				tt.method,
				tt.path,
				strings.NewReader(tt.body),
			)

			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf(
					"expected status %d, got %d",
					tt.wantCode,
					rec.Code,
				)
			}
		})
	}
}

func TestRoutes_AccountIDParam(t *testing.T) {
	accountService := &accountServiceStub{}
	router := New(
		accountHandler.New(accountService),
		transactionHandler.New(transactionServiceStub{}),
	)

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/accounts/123",
		nil,
	)

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec.Code,
		)
	}

	if accountService.foundID != 123 {
		t.Errorf(
			"expected service to receive account ID 123, got %d",
			accountService.foundID,
		)
	}

	var response domain.AccountResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode account response: %v", err)
	}

	if response.AccountID != 123 {
		t.Errorf("expected account ID 123, got %d", response.AccountID)
	}
}
