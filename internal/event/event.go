package event

import (
	"context"
	"sync"
	"time"
)

type Type string

const (
	SimulationStarted Type = "SIMULATION_STARTED"
	SimulationStopped Type = "SIMULATION_STOPPED"
	ResourceProduced  Type = "RESOURCE_PRODUCED"
	ResourceConsumed  Type = "RESOURCE_CONSUMED"
	ResourceLow       Type = "RESOURCE_LOW"
	SystemDegraded    Type = "SYSTEM_DEGRADED"
	SystemFailed      Type = "SYSTEM_FAILED"
	SystemRecovered   Type = "SYSTEM_RECOVERED"
	DustStormStarted  Type = "DUST_STORM_STARTED"
	DustStormEnded    Type = "DUST_STORM_ENDED"
	EnergyAllocated   Type = "ENERGY_ALLOCATED"
)

type Event struct {
	ID           string         `json:"id"`
	Type         Type           `json:"type"`
	SimulationID string         `json:"simulation_id"`
	ColonyID     string         `json:"colony_id"`
	VirtualTime  int64          `json:"virtual_time_hours"`
	OccurredAt   time.Time      `json:"occurred_at"`
	Data         map[string]any `json:"data,omitempty"`
}

type Handler func(context.Context, Event) error

type Bus interface {
	Publish(context.Context, Event) error
	Subscribe(Type, Handler)
}

type MemoryBus struct {
	mu       sync.RWMutex
	handlers map[Type][]Handler
}

func NewMemoryBus() *MemoryBus { return &MemoryBus{handlers: make(map[Type][]Handler)} }

func (b *MemoryBus) Subscribe(t Type, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[t] = append(b.handlers[t], h)
}

func (b *MemoryBus) Publish(ctx context.Context, e Event) error {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers[e.Type]...)
	b.mu.RUnlock()
	for _, h := range hs {
		if err := h(ctx, e); err != nil {
			return err
		}
	}
	return nil
}
