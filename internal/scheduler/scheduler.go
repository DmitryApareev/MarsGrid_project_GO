package scheduler

import (
	"sort"

	"github.com/dmitryapareev/marsgrid/internal/domain"
)

type Scheduler interface {
	Allocate(available float64, systems []*domain.System) []Allocation
}

type Allocation struct {
	SystemID string
	Amount   float64
	Status   domain.SystemStatus
}

type Priority struct{}

func (Priority) Allocate(available float64, systems []*domain.System) []Allocation {
	ordered := append([]*domain.System(nil), systems...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Priority == ordered[j].Priority {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Priority > ordered[j].Priority
	})
	result := make([]Allocation, 0, len(ordered))
	for _, system := range ordered {
		if system.Status == domain.Failed {
			result = append(result, Allocation{SystemID: system.ID, Status: domain.Failed})
			continue
		}
		amount := min(max(available, 0), system.RequiredEnergy)
		available -= amount
		status := domain.Healthy
		switch {
		case amount < system.MinimumRequiredEnergy:
			status = domain.Offline
		case amount < system.RequiredEnergy:
			status = domain.Degraded
		}
		result = append(result, Allocation{SystemID: system.ID, Amount: amount, Status: status})
	}
	return result
}
