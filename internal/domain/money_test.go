package domain

import (
	"encoding/json"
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
