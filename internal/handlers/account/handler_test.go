package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/go-chi/chi/v5"
)

type mockService struct {
	createCalls   int
	findByIDCalls int

	createFn func(
		context.Context,
		string,
	) (*domain.Account, error)

	findByIDFn func(
		context.Context,
		int64,
	) (*domain.Account, error)
}

func (m *mockService) Create(
	ctx context.Context,
	documentNumber string,
) (*domain.Account, error) {
	m.createCalls++

	return m.createFn(ctx, documentNumber)
}

func (m *mockService) FindByID(
	ctx context.Context,
	id int64,
) (*domain.Account, error) {
	m.findByIDCalls++

	return m.findByIDFn(ctx, id)
}

func TestHandler_Create(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	tests := []struct {
		name            string
		input           string
		serviceError    error
		want            *domain.AccountResponse
		wantCode        int
		wantErrorCode   string
		wantCreateCalls int
	}{
		{
			name:  "creates account successfully",
			input: `{"document_number":"12345678900"}`,
			want: &domain.AccountResponse{
				AccountID:      1,
				DocumentNumber: "12345678900",
			},
			wantCode:        http.StatusCreated,
			wantCreateCalls: 1,
		},
		{
			name:            "malformed JSON",
			input:           `{"document_number":`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "empty request body",
			input:           "",
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "unknown field",
			input:           `{"document_number":"123","account_id":99}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "invalid document type",
			input:           `{"document_number":12345678900}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "invalid document number",
			input:           `{"document_number":""}`,
			serviceError:    domain.ErrInvalidDocumentNumber,
			wantCode:        http.StatusUnprocessableEntity,
			wantErrorCode:   "INVALID_DOCUMENT_NUMBER",
			wantCreateCalls: 1,
		},
		{
			name:            "duplicate document",
			input:           `{"document_number":"12345678900"}`,
			serviceError:    domain.ErrAccountAlreadyExists,
			wantCode:        http.StatusConflict,
			wantErrorCode:   "ACCOUNT_ALREADY_EXISTS",
			wantCreateCalls: 1,
		},
		{
			name:            "unexpected service error",
			input:           `{"document_number":"12345678900"}`,
			serviceError:    errDatabaseUnavailable,
			wantCode:        http.StatusInternalServerError,
			wantErrorCode:   "INTERNAL_SERVER_ERROR",
			wantCreateCalls: 1,
		},
		{
			name:            "multiple JSON objects",
			input:           `{"document_number":"123"}{}`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "trailing invalid content",
			input:           `{"document_number":"123"}abc`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name:            "null request body",
			input:           `null`,
			wantCode:        http.StatusBadRequest,
			wantErrorCode:   "INVALID_REQUEST_BODY",
			wantCreateCalls: 0,
		},
		{
			name: "request body exceeds size limit",
			input: `{"document_number":"` +
				strings.Repeat("1", 1<<20) + `"}`,
			wantCode:        http.StatusRequestEntityTooLarge,
			wantErrorCode:   "REQUEST_BODY_TOO_LARGE",
			wantCreateCalls: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &mockService{
				createFn: func(
					_ context.Context,
					documentNumber string,
				) (*domain.Account, error) {
					if tt.serviceError != nil {
						return nil, tt.serviceError
					}

					return &domain.Account{
						ID:             1,
						DocumentNumber: documentNumber,
					}, nil
				},
			}

			handler := New(service)

			req := httptest.NewRequest(
				http.MethodPost,
				"/accounts",
				strings.NewReader(tt.input),
			)
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			handler.Create(rec, req)

			if service.createCalls != tt.wantCreateCalls {
				t.Errorf(
					"expected %d Create calls, got %d",
					tt.wantCreateCalls,
					service.createCalls,
				)
			}

			assertResponse(
				t,
				rec,
				tt.wantCode,
				tt.wantErrorCode,
				tt.want,
			)
		})
	}
}

func TestHandler_FindByID(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	tests := []struct {
		name              string
		input             string
		serviceError      error
		wantID            int64
		want              *domain.AccountResponse
		wantCode          int
		wantErrorCode     string
		wantFindByIDCalls int
	}{
		{
			name:   "finds account successfully",
			input:  "/accounts/42",
			wantID: 42,
			want: &domain.AccountResponse{
				AccountID:      42,
				DocumentNumber: "12345678900",
			},
			wantCode:          http.StatusOK,
			wantFindByIDCalls: 1,
		},
		{
			name:              "non-numeric ID",
			input:             "/accounts/abc",
			wantCode:          http.StatusBadRequest,
			wantErrorCode:     "INVALID_ACCOUNT_ID",
			wantFindByIDCalls: 0,
		},
		{
			name:              "decimal ID",
			input:             "/accounts/1.5",
			wantCode:          http.StatusBadRequest,
			wantErrorCode:     "INVALID_ACCOUNT_ID",
			wantFindByIDCalls: 0,
		},
		{
			name:              "ID exceeds int64 limit",
			input:             "/accounts/9223372036854775808",
			wantCode:          http.StatusBadRequest,
			wantErrorCode:     "INVALID_ACCOUNT_ID",
			wantFindByIDCalls: 0,
		},
		{
			name:              "zero ID",
			input:             "/accounts/0",
			wantID:            0,
			serviceError:      domain.ErrInvalidAccountID,
			wantCode:          http.StatusUnprocessableEntity,
			wantErrorCode:     "INVALID_ACCOUNT_ID",
			wantFindByIDCalls: 1,
		},
		{
			name:              "negative ID",
			input:             "/accounts/-1",
			wantID:            -1,
			serviceError:      domain.ErrInvalidAccountID,
			wantCode:          http.StatusUnprocessableEntity,
			wantErrorCode:     "INVALID_ACCOUNT_ID",
			wantFindByIDCalls: 1,
		},
		{
			name:              "account not found",
			input:             "/accounts/999",
			wantID:            999,
			serviceError:      domain.ErrAccountNotFound,
			wantCode:          http.StatusNotFound,
			wantErrorCode:     "ACCOUNT_NOT_FOUND",
			wantFindByIDCalls: 1,
		},
		{
			name:              "unexpected service error",
			input:             "/accounts/42",
			wantID:            42,
			serviceError:      errDatabaseUnavailable,
			wantCode:          http.StatusInternalServerError,
			wantErrorCode:     "INTERNAL_SERVER_ERROR",
			wantFindByIDCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &mockService{
				findByIDFn: func(
					_ context.Context,
					id int64,
				) (*domain.Account, error) {
					if id != tt.wantID {
						t.Errorf(
							"expected service to receive ID %d, got %d",
							tt.wantID,
							id,
						)
					}

					if tt.serviceError != nil {
						return nil, tt.serviceError
					}

					return &domain.Account{
						ID:             id,
						DocumentNumber: "12345678900",
					}, nil
				},
			}

			handler := New(service)

			router := chi.NewRouter()
			router.Get("/accounts/{id}", handler.FindByID)

			req := httptest.NewRequest(
				http.MethodGet,
				tt.input,
				nil,
			)

			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if service.findByIDCalls != tt.wantFindByIDCalls {
				t.Errorf(
					"expected %d FindByID calls, got %d",
					tt.wantFindByIDCalls,
					service.findByIDCalls,
				)
			}

			assertResponse(
				t,
				rec,
				tt.wantCode,
				tt.wantErrorCode,
				tt.want,
			)
		})
	}
}

func assertResponse(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	wantCode int,
	wantErrorCode string,
	want *domain.AccountResponse,
) {
	t.Helper()

	if rec.Code != wantCode {
		t.Fatalf(
			"expected status %d, got %d, body: %s",
			wantCode,
			rec.Code,
			rec.Body.String(),
		)
	}

	contentType := rec.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Errorf(
			"expected application/json, got %q",
			contentType,
		)
	}

	if wantErrorCode != "" {
		var response domain.ErrorResponse

		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to decode error response: %v", err)
		}

		if response.Error.Code != wantErrorCode {
			t.Errorf(
				"expected error code %q, got %q",
				wantErrorCode,
				response.Error.Code,
			)
		}

		if response.Error.Message == "" {
			t.Error("expected a non-empty error message")
		}

		return
	}

	var response domain.AccountResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode account response: %v", err)
	}

	if response.AccountID != want.AccountID {
		t.Errorf(
			"expected account ID %d, got %d",
			want.AccountID,
			response.AccountID,
		)
	}

	if response.DocumentNumber != want.DocumentNumber {
		t.Errorf(
			"expected document number %q, got %q",
			want.DocumentNumber,
			response.DocumentNumber,
		)
	}
}
