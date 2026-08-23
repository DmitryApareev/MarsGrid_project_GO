package scheduler

import (
	"github.com/dmitryapareev/marsgrid/internal/domain"
	"testing"
)

func TestPriorityAllocate(t *testing.T) {
	tests := []struct {
		name      string
		available float64
		systems   []*domain.System
		want      map[string]Allocation
	}{
		{"enough", 500, []*domain.System{{ID: "a", Priority: 100, RequiredEnergy: 200, MinimumRequiredEnergy: 100}, {ID: "b", Priority: 90, RequiredEnergy: 200, MinimumRequiredEnergy: 100}}, map[string]Allocation{"a": {Amount: 200, Status: domain.Healthy}, "b": {Amount: 200, Status: domain.Healthy}}},
		{"critical first", 250, []*domain.System{{ID: "low", Priority: 1, RequiredEnergy: 200, MinimumRequiredEnergy: 100}, {ID: "critical", Priority: 100, RequiredEnergy: 200, MinimumRequiredEnergy: 150}}, map[string]Allocation{"critical": {Amount: 200, Status: domain.Healthy}, "low": {Amount: 50, Status: domain.Offline}}},
		{"partial", 350, []*domain.System{{ID: "a", Priority: 100, RequiredEnergy: 200, MinimumRequiredEnergy: 100}, {ID: "b", Priority: 90, RequiredEnergy: 200, MinimumRequiredEnergy: 100}}, map[string]Allocation{"a": {Amount: 200, Status: domain.Healthy}, "b": {Amount: 150, Status: domain.Degraded}}},
		{"same priority deterministic", 150, []*domain.System{{ID: "b", Priority: 10, RequiredEnergy: 100, MinimumRequiredEnergy: 60}, {ID: "a", Priority: 10, RequiredEnergy: 100, MinimumRequiredEnergy: 60}}, map[string]Allocation{"a": {Amount: 100, Status: domain.Healthy}, "b": {Amount: 50, Status: domain.Offline}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Priority{}.Allocate(tt.available, tt.systems)
			for _, a := range got {
				w := tt.want[a.SystemID]
				if a.Amount != w.Amount || a.Status != w.Status {
					t.Fatalf("%s: got %#v want %#v", a.SystemID, a, w)
				}
			}
		})
	}
}
