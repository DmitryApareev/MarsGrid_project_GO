package resource

import "github.com/dmitryapareev/marsgrid/internal/domain"

type Change struct {
	Before, Produced, Consumed, After float64
	Low                               bool
}

func Apply(r *domain.Resource, produced, requested float64) Change {
	before := r.CurrentAmount
	if produced < 0 {
		produced = 0
	}
	if requested < 0 {
		requested = 0
	}
	available := min(r.Capacity, before+produced)
	consumed := min(available, requested)
	r.CurrentAmount = available - consumed
	return Change{Before: before, Produced: min(produced, r.Capacity-before), Consumed: consumed, After: r.CurrentAmount, Low: r.CurrentAmount <= r.LowThreshold}
}
