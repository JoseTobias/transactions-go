package domain

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestMoney_MarshalJSON(t *testing.T) {
	tests := []struct {
		name   string
		amount Money
		want   string
	}{
		{"positive amount", 12345, "123.45"},
		{"negative amount", -12345, "-123.45"},
		{"integer amount", 10000, "100.00"},
		{"single cent", 1, "0.01"},
		{"negative single cent", -1, "-0.01"},
		{"zero", 0, "0.00"},
		{"single decimal place", 150, "1.50"},
		{"maximum int64", math.MaxInt64, "92233720368547758.07"},
		{"minimum int64", math.MinInt64, "-92233720368547758.08"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := json.Marshal(tt.amount)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(result) != tt.want {
				t.Errorf(
					"expected %s, got %s",
					tt.want,
					result,
				)
			}
		})
	}
}

func TestParseMoney(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      Money
		wantError error
	}{
		{
			name:  "integer amount",
			input: "100",
			want:  10000,
		},
		{
			name:  "single decimal place",
			input: "100.5",
			want:  10050,
		},
		{
			name:  "two decimal places",
			input: "100.55",
			want:  10055,
		},
		{
			name:  "single cent",
			input: "0.01",
			want:  1,
		},
		{
			name:  "decimal precision",
			input: "0.29",
			want:  29,
		},
		{
			name:  "maximum int64",
			input: "92233720368547758.07",
			want:  math.MaxInt64,
		},
		{
			name:      "overflow by one cent",
			input:     "92233720368547758.08",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "empty amount",
			input:     "",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "missing integer part",
			input:     ".50",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "missing fractional part",
			input:     "100.",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "negative amount",
			input:     "-100.50",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "zero amount",
			input:     "0",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "zero decimal amount",
			input:     "0.00",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "more than two decimal places",
			input:     "100.999",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "invalid characters",
			input:     "10a.50",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "multiple decimal separators",
			input:     "1..2",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "comma separator",
			input:     "100,50",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "scientific notation",
			input:     "1e3",
			wantError: ErrInvalidAmount,
		},
		{
			name:      "surrounding spaces",
			input:     " 100.50 ",
			wantError: ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, err := ParseMoney(tt.input)

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}

			if amount != tt.want {
				t.Errorf(
					"expected amount %d, got %d",
					tt.want,
					amount,
				)
			}
		})
	}
}
