package simulation

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/dmitryapareev/marsgrid/internal/event"
	"github.com/dmitryapareev/marsgrid/internal/resource"
	"github.com/dmitryapareev/marsgrid/internal/scheduler"
	"github.com/google/uuid"
)

var ErrPaused = errors.New("simulation is paused")

type Handler func(context.Context, *Engine, ScheduledEvent) error

type Engine struct {
	SimulationID string
	ColonyID     string
	State        *domain.State
	bus          event.Bus
	scheduler    scheduler.Scheduler
	queue        eventQueue
	sequence     uint64
	paused       bool
	handlers     map[EventKind]Handler
}

func New(simulationID, colonyID string, state *domain.State, bus event.Bus, s scheduler.Scheduler) *Engine {
	if state.Systems == nil {
		state.Systems = make(map[string]*domain.System)
	}
	if state.Resources == nil {
		state.Resources = make(map[domain.ResourceType]*domain.Resource)
	}
	if state.ActiveFailures == nil {
		state.ActiveFailures = make(map[string]domain.ActiveFailure)
	}
	e := &Engine{SimulationID: simulationID, ColonyID: colonyID, State: state, bus: bus, scheduler: s, handlers: make(map[EventKind]Handler)}
	e.handlers[Tick] = func(ctx context.Context, e *Engine, _ ScheduledEvent) error { return e.tick(ctx) }
	e.handlers[EndDustStorm] = func(ctx context.Context, e *Engine, se ScheduledEvent) error { return e.endDustStorm(ctx, se) }
	for id, failure := range state.ActiveFailures {
		if failure.Type == domain.DustStormFailure && failure.EndsAt > state.VirtualTime {
			e.Schedule(failure.EndsAt, EndDustStorm, map[string]any{"failure_id": id})
		}
	}
	return e
}

func (e *Engine) Handle(kind EventKind, h Handler) { e.handlers[kind] = h }
func (e *Engine) Schedule(at int64, kind EventKind, data map[string]any) {
	e.sequence++
	heap.Push(&e.queue, ScheduledEvent{At: at, Kind: kind, Data: data, sequence: e.sequence})
}
func (e *Engine) Pause()  { e.paused = true }
func (e *Engine) Resume() { e.paused = false }

func (e *Engine) Run(ctx context.Context, hours int64) error {
	if e.paused {
		return ErrPaused
	}
	if hours < 0 {
		return errors.New("hours must be non-negative")
	}
	target := e.State.VirtualTime + hours
	if err := e.publish(ctx, event.SimulationStarted, nil); err != nil {
		return err
	}
	if hours > 0 && e.State.Resources[domain.Energy] != nil && !e.hasScheduled(Tick) {
		e.Schedule(e.State.VirtualTime+1, Tick, nil)
	}
	for len(e.queue) > 0 && e.queue[0].At <= target {
		if err := ctx.Err(); err != nil {
			return err
		}
		se := pop(&e.queue)
		e.State.VirtualTime = se.At
		h, ok := e.handlers[se.Kind]
		if !ok {
			return fmt.Errorf("unknown event kind %q", se.Kind)
		}
		if err := h(ctx, e, se); err != nil {
			return err
		}
	}
	e.State.VirtualTime = target
	return e.publish(ctx, event.SimulationStopped, nil)
}

func (e *Engine) hasScheduled(kind EventKind) bool {
	for _, scheduled := range e.queue {
		if scheduled.Kind == kind {
			return true
		}
	}
	return false
}

func (e *Engine) tick(ctx context.Context) error {
	energy := e.State.Resources[domain.Energy]
	if energy == nil {
		return errors.New("energy resource is missing")
	}
	production := 0.0
	consumers := make([]*domain.System, 0)
	for _, s := range e.State.Systems {
		if s.Type == domain.SolarFarm {
			production += s.MaxOutput * s.EffectiveRatio()
		} else if s.RequiredEnergy > 0 {
			consumers = append(consumers, s)
		}
	}
	energyChange := resource.Apply(energy, production, 0)
	allocations := e.scheduler.Allocate(energy.CurrentAmount, consumers)
	consumed := 0.0
	for _, a := range allocations {
		s := e.State.Systems[a.SystemID]
		previous := s.Status
		s.AllocatedEnergy, s.Status = a.Amount, a.Status
		if s.Status == domain.Healthy && s.Efficiency < 1 {
			s.Status = domain.Degraded
		}
		consumed += a.Amount
		if err := e.publish(ctx, event.EnergyAllocated, map[string]any{"system_id": s.ID, "amount": a.Amount}); err != nil {
			return err
		}
		if previous != s.Status && (s.Status == domain.Degraded || s.Status == domain.Offline) {
			if err := e.publish(ctx, event.SystemDegraded, map[string]any{"system_id": s.ID, "status": s.Status}); err != nil {
				return err
			}
		}
	}
	energyConsumed := resource.Apply(energy, 0, consumed)
	if energyChange.Produced > 0 {
		_ = e.publish(ctx, event.ResourceProduced, map[string]any{"resource": domain.Energy, "amount": energyChange.Produced})
	}
	if err := e.resourceEvents(ctx, energy, energyConsumed); err != nil {
		return err
	}
	oxygenProduction, waterProduction := 0.0, 0.0
	for _, s := range e.State.Systems {
		switch s.Type {
		case domain.OxygenPlant:
			oxygenProduction += s.MaxOutput * s.EffectiveRatio()
		case domain.WaterRecycler:
			waterProduction += s.MaxOutput * s.EffectiveRatio()
		}
	}
	if r := e.State.Resources[domain.Oxygen]; r != nil {
		c := resource.Apply(r, oxygenProduction, habitatDemand(e.State, domain.Oxygen))
		if err := e.resourceEvents(ctx, r, c); err != nil {
			return err
		}
	}
	if r := e.State.Resources[domain.Water]; r != nil {
		c := resource.Apply(r, waterProduction, habitatDemand(e.State, domain.Water))
		if err := e.resourceEvents(ctx, r, c); err != nil {
			return err
		}
	}
	e.degradeHabitats()
	e.Schedule(e.State.VirtualTime+1, Tick, nil)
	return nil
}

func habitatDemand(state *domain.State, typ domain.ResourceType) float64 {
	total := 0.0
	for _, s := range state.Systems {
		if s.Type == domain.Habitat && s.Status != domain.Failed && s.Status != domain.Offline {
			if typ == domain.Oxygen {
				total += 30
			}
			if typ == domain.Water {
				total += 20
			}
		}
	}
	return total
}
func (e *Engine) resourceEvents(ctx context.Context, r *domain.Resource, c resource.Change) error {
	if c.Produced > 0 {
		if err := e.publish(ctx, event.ResourceProduced, map[string]any{"resource": r.Type, "amount": c.Produced}); err != nil {
			return err
		}
	}
	if c.Consumed > 0 {
		if err := e.publish(ctx, event.ResourceConsumed, map[string]any{"resource": r.Type, "amount": c.Consumed}); err != nil {
			return err
		}
	}
	if c.Low {
		return e.publish(ctx, event.ResourceLow, map[string]any{"resource": r.Type, "current": r.CurrentAmount, "threshold": r.LowThreshold})
	}
	return nil
}
func (e *Engine) degradeHabitats() {
	for _, s := range e.State.Systems {
		if s.Type == domain.Habitat && s.Status != domain.Failed {
			o, w := e.State.Resources[domain.Oxygen], e.State.Resources[domain.Water]
			if o == nil || w == nil || o.CurrentAmount <= 0 || w.CurrentAmount <= 0 {
				s.Status = domain.Degraded
				s.Health = max(0, s.Health-0.05)
			}
		}
	}
}
func (e *Engine) publish(ctx context.Context, typ event.Type, data map[string]any) error {
	return e.bus.Publish(ctx, event.Event{ID: uuid.NewString(), Type: typ, SimulationID: e.SimulationID, ColonyID: e.ColonyID, VirtualTime: e.State.VirtualTime, OccurredAt: time.Now().UTC(), Data: data})
}

func (e *Engine) StartDustStorm(ctx context.Context, duration int64, severity float64) error {
	if duration <= 0 || severity < 0 || severity > 1 {
		return errors.New("invalid dust storm parameters")
	}
	id := uuid.NewString()
	e.State.ActiveFailures[id] = domain.ActiveFailure{ID: id, Type: domain.DustStormFailure, Severity: severity, EndsAt: e.State.VirtualTime + duration}
	e.recalculateSolarEfficiency()
	e.Schedule(e.State.VirtualTime+duration, EndDustStorm, map[string]any{"failure_id": id, "severity": severity})
	return e.publish(ctx, event.DustStormStarted, map[string]any{"failure_id": id, "severity": severity, "duration_hours": duration})
}
func (e *Engine) endDustStorm(ctx context.Context, se ScheduledEvent) error {
	id, _ := se.Data["failure_id"].(string)
	if _, ok := e.State.ActiveFailures[id]; !ok {
		return nil
	}
	delete(e.State.ActiveFailures, id)
	e.recalculateSolarEfficiency()
	return e.publish(ctx, event.DustStormEnded, map[string]any{"failure_id": id})
}
func (e *Engine) recalculateSolarEfficiency() {
	modifier := 1.0
	for _, f := range e.State.ActiveFailures {
		if f.Type == domain.DustStormFailure {
			modifier *= 1 - f.Severity
		}
	}
	for _, s := range e.State.Systems {
		if s.Type == domain.SolarFarm && s.Status != domain.Failed {
			base := 1.0
			for _, f := range e.State.ActiveFailures {
				if f.Type == domain.DegradationFailure && f.SystemID == s.ID {
					base = min(base, f.Severity)
				}
			}
			s.Efficiency = base * modifier
			if modifier < 1 {
				s.Status = domain.Degraded
			} else if base < 1 {
				s.Status = domain.Degraded
			} else {
				s.Status = domain.Healthy
			}
		}
	}
}
func (e *Engine) FailSystem(ctx context.Context, id string) error {
	s, ok := e.State.Systems[id]
	if !ok {
		return errors.New("system not found")
	}
	s.Status = domain.Failed
	s.AllocatedEnergy = 0
	failureID := uuid.NewString()
	e.State.ActiveFailures[failureID] = domain.ActiveFailure{ID: failureID, Type: domain.SystemFailure, SystemID: id, Severity: 1}
	return e.publish(ctx, event.SystemFailed, map[string]any{"system_id": id, "failure_id": failureID})
}
func (e *Engine) DegradeSystem(ctx context.Context, id string, eff float64) error {
	s, ok := e.State.Systems[id]
	if !ok {
		return errors.New("system not found")
	}
	if eff < 0 || eff > 1 {
		return errors.New("efficiency must be between zero and one")
	}
	s.Status = domain.Degraded
	s.Efficiency = eff
	failureID := uuid.NewString()
	e.State.ActiveFailures[failureID] = domain.ActiveFailure{ID: failureID, Type: domain.DegradationFailure, SystemID: id, Severity: eff}
	if s.Type == domain.SolarFarm {
		e.recalculateSolarEfficiency()
	}
	return e.publish(ctx, event.SystemDegraded, map[string]any{"system_id": id, "efficiency": eff, "failure_id": failureID})
}
func (e *Engine) RecoverSystem(ctx context.Context, id string) error {
	s, ok := e.State.Systems[id]
	if !ok {
		return errors.New("system not found")
	}
	s.Status = domain.Healthy
	s.Health = 1
	s.Efficiency = 1
	for failureID, failure := range e.State.ActiveFailures {
		if failure.SystemID == id {
			delete(e.State.ActiveFailures, failureID)
		}
	}
	if s.Type == domain.SolarFarm {
		e.recalculateSolarEfficiency()
	}
	return e.publish(ctx, event.SystemRecovered, map[string]any{"system_id": id})
}
