package account

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type mockRepository struct {
	createCalls   int
	findByIDCalls int

	createFn func(
		context.Context,
		domain.Account,
	) (*domain.Account, error)

	findByIDFn func(
		context.Context,
		int64,
	) (*domain.Account, error)
}

func (m *mockRepository) Create(
	ctx context.Context,
	account domain.Account,
) (*domain.Account, error) {
	m.createCalls++

	return m.createFn(ctx, account)
}

func (m *mockRepository) FindByID(
	ctx context.Context,
	id int64,
) (*domain.Account, error) {
	m.findByIDCalls++

	return m.findByIDFn(ctx, id)
}

func TestService_Create(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	tests := []struct {
		name            string
		input           string
		repositoryError error
		want            *domain.Account
		wantError       error
		wantCreateCalls int
	}{
		{
			name:  "valid document",
			input: "000",
			want: &domain.Account{
				ID:             1,
				DocumentNumber: "000",
			},
			wantCreateCalls: 1,
		},
		{
			name:  "trims surrounding spaces",
			input: " 000 ",
			want: &domain.Account{
				ID:             1,
				DocumentNumber: "000",
			},
			wantCreateCalls: 1,
		},
		{
			name:            "empty document",
			input:           "",
			wantError:       domain.ErrInvalidDocumentNumber,
			wantCreateCalls: 0,
		},
		{
			name:            "whitespace only document",
			input:           "   ",
			wantError:       domain.ErrInvalidDocumentNumber,
			wantCreateCalls: 0,
		},
		{
			name:            "duplicate document",
			input:           "000",
			repositoryError: domain.ErrAccountAlreadyExists,
			wantError:       domain.ErrAccountAlreadyExists,
			wantCreateCalls: 1,
		},
		{
			name:            "unexpected repository error",
			input:           "000",
			repositoryError: errDatabaseUnavailable,
			wantError:       errDatabaseUnavailable,
			wantCreateCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &mockRepository{
				createFn: func(
					_ context.Context,
					account domain.Account,
				) (*domain.Account, error) {
					if tt.repositoryError != nil {
						return nil, tt.repositoryError
					}

					account.ID = 1

					return &account, nil
				},
			}

			s := New(repository)

			acc, err := s.Create(t.Context(), tt.input)

			if repository.createCalls != tt.wantCreateCalls {
				t.Errorf(
					"expected %d Create calls, got %d",
					tt.wantCreateCalls,
					repository.createCalls,
				)
			}

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}

			if tt.wantError != nil {
				if acc != nil {
					t.Errorf("expected nil account, got %+v", acc)
				}

				return
			}

			if acc == nil {
				t.Fatal("expected account, got nil")
			}

			if acc.ID != tt.want.ID {
				t.Errorf(
					"expected ID %d, got %d",
					tt.want.ID,
					acc.ID,
				)
			}

			if acc.DocumentNumber != tt.want.DocumentNumber {
				t.Errorf(
					"expected document %q, got %q",
					tt.want.DocumentNumber,
					acc.DocumentNumber,
				)
			}
		})
	}
}

func TestService_FindByID(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	createdAt := time.Date(
		2026, 1, 1, 0, 0, 0, 0, time.UTC,
	)

	tests := []struct {
		name              string
		input             int64
		repositoryError   error
		want              *domain.Account
		wantError         error
		wantFindByIDCalls int
	}{
		{
			name:  "valid account ID",
			input: 42,
			want: &domain.Account{
				ID:             42,
				DocumentNumber: "000",
				CreatedAt:      createdAt,
			},
			wantFindByIDCalls: 1,
		},
		{
			name:              "zero ID",
			input:             0,
			wantError:         domain.ErrInvalidAccountID,
			wantFindByIDCalls: 0,
		},
		{
			name:              "negative ID",
			input:             -1,
			wantError:         domain.ErrInvalidAccountID,
			wantFindByIDCalls: 0,
		},
		{
			name:              "account not found",
			input:             999,
			repositoryError:   domain.ErrAccountNotFound,
			wantError:         domain.ErrAccountNotFound,
			wantFindByIDCalls: 1,
		},
		{
			name:              "unexpected repository error",
			input:             1,
			repositoryError:   errDatabaseUnavailable,
			wantError:         errDatabaseUnavailable,
			wantFindByIDCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &mockRepository{
				findByIDFn: func(
					_ context.Context,
					id int64,
				) (*domain.Account, error) {
					if id != tt.input {
						t.Errorf(
							"expected repository to receive ID %d, got %d",
							tt.input,
							id,
						)
					}

					if tt.repositoryError != nil {
						return nil, tt.repositoryError
					}

					return &domain.Account{
						ID:             id,
						DocumentNumber: "000",
						CreatedAt:      createdAt,
					}, nil
				},
			}

			s := New(repository)

			acc, err := s.FindByID(t.Context(), tt.input)

			if repository.findByIDCalls != tt.wantFindByIDCalls {
				t.Errorf(
					"expected %d FindByID calls, got %d",
					tt.wantFindByIDCalls,
					repository.findByIDCalls,
				)
			}

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}

			if tt.wantError != nil {
				if acc != nil {
					t.Errorf("expected nil account, got %+v", acc)
				}

				return
			}

			if acc == nil {
				t.Fatal("expected account, got nil")
			}

			if acc.ID != tt.want.ID {
				t.Errorf(
					"expected ID %d, got %d",
					tt.want.ID,
					acc.ID,
				)
			}

			if acc.DocumentNumber != tt.want.DocumentNumber {
				t.Errorf(
					"expected document %q, got %q",
					tt.want.DocumentNumber,
					acc.DocumentNumber,
				)
			}

			if !acc.CreatedAt.Equal(tt.want.CreatedAt) {
				t.Errorf(
					"expected creation time %v, got %v",
					tt.want.CreatedAt,
					acc.CreatedAt,
				)
			}
		})
	}
}
