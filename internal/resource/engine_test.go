package resource

import (
	"github.com/dmitryapareev/marsgrid/internal/domain"
	"testing"
)

func TestApply(t *testing.T) {
	tests := []struct {
		name                                 string
		start, cap, produced, consumed, want float64
	}{
		{"production", 10, 100, 20, 0, 30}, {"consumption", 50, 100, 0, 20, 30}, {"capacity", 90, 100, 50, 0, 100}, {"never negative", 10, 100, 0, 50, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &domain.Resource{CurrentAmount: tt.start, Capacity: tt.cap}
			Apply(r, tt.produced, tt.consumed)
			if r.CurrentAmount != tt.want {
				t.Fatalf("got %v want %v", r.CurrentAmount, tt.want)
			}
		})
	}
}
