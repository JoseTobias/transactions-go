package domain

import (
	"errors"
	"testing"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name         string
		document     string
		wantDocument string
		wantErr      error
	}{
		{
			name:         "valid document",
			document:     "12345678900",
			wantDocument: "12345678900",
		},
		{
			name:         "preserves leading zero",
			document:     "01234567890",
			wantDocument: "01234567890",
		},
		{
			name:         "trims surrounding spaces",
			document:     "  12345678900  ",
			wantDocument: "12345678900",
		},
		{
			name:     "empty document",
			document: "",
			wantErr:  ErrInvalidDocumentNumber,
		},
		{
			name:     "whitespace only document",
			document: "   ",
			wantErr:  ErrInvalidDocumentNumber,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewAccount(tt.document)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if tt.wantErr != nil {
				return
			}

			if account.DocumentNumber != tt.wantDocument {
				t.Errorf(
					"expected document %q, got %q",
					tt.wantDocument,
					account.DocumentNumber,
				)
			}
		})
	}
}
