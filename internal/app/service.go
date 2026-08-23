package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/dmitryapareev/marsgrid/internal/event"
	"github.com/dmitryapareev/marsgrid/internal/scheduler"
	"github.com/dmitryapareev/marsgrid/internal/simulation"
	"github.com/dmitryapareev/marsgrid/internal/storage"
	"github.com/google/uuid"
)

var ErrInvalid = errors.New("invalid input")

type Service struct {
	repo   storage.Repository
	logger *slog.Logger
}

func New(repo storage.Repository, logger *slog.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) CreateColony(ctx context.Context, name string) (domain.Colony, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Colony{}, ErrInvalid
	}
	now := time.Now().UTC()
	c := domain.Colony{ID: uuid.NewString(), Name: name, CreatedAt: now}
	systems, resources := defaults(c.ID)
	if err := s.repo.CreateColony(ctx, c, systems, resources); err != nil {
		return domain.Colony{}, err
	}
	return c, nil
}
func (s *Service) ListColonies(ctx context.Context) ([]domain.Colony, error) {
	return s.repo.ListColonies(ctx)
}
func (s *Service) GetColony(ctx context.Context, id string) (domain.Colony, error) {
	return s.repo.GetColony(ctx, id)
}
func (s *Service) ListSystems(ctx context.Context, id string) ([]domain.System, error) {
	if _, err := s.repo.GetColony(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListSystems(ctx, id)
}
func (s *Service) ListResources(ctx context.Context, id string) ([]domain.Resource, error) {
	if _, err := s.repo.GetColony(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListResources(ctx, id)
}
func (s *Service) CreateRun(ctx context.Context, colonyID string) (domain.SimulationRun, error) {
	if _, err := s.repo.GetColony(ctx, colonyID); err != nil {
		return domain.SimulationRun{}, err
	}
	now := time.Now().UTC()
	r := domain.SimulationRun{ID: uuid.NewString(), ColonyID: colonyID, Status: domain.RunCreated, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateRun(ctx, r); err != nil {
		return domain.SimulationRun{}, err
	}
	return r, nil
}
func (s *Service) GetRun(ctx context.Context, id string) (domain.SimulationRun, error) {
	return s.repo.GetRun(ctx, id)
}

func (s *Service) Run(ctx context.Context, id string, hours int64) (domain.SimulationRun, error) {
	if hours <= 0 || hours > 8760 {
		return domain.SimulationRun{}, ErrInvalid
	}
	run, state, engine, events, err := s.engine(ctx, id)
	if err != nil {
		return run, err
	}
	run.Status = domain.RunRunning
	s.logger.InfoContext(ctx, "simulation_started", "simulation_id", run.ID, "colony_id", run.ColonyID, "virtual_time", state.VirtualTime)
	engine.Resume()
	if err = engine.Run(ctx, hours); err != nil {
		return run, err
	}
	run.Status = domain.RunStopped
	run.VirtualTime = state.VirtualTime
	run.UpdatedAt = time.Now().UTC()
	if err = s.repo.SaveRunState(ctx, run, state, *events); err != nil {
		return run, err
	}
	s.logger.InfoContext(ctx, "simulation_finished", "simulation_id", run.ID, "colony_id", run.ColonyID, "virtual_time", state.VirtualTime)
	return run, nil
}
func (s *Service) Pause(ctx context.Context, id string) (domain.SimulationRun, error) {
	run, err := s.repo.GetRun(ctx, id)
	if err != nil {
		return run, err
	}
	state, err := s.repo.LoadState(ctx, id)
	if err != nil {
		return run, err
	}
	run.Status = domain.RunPaused
	run.UpdatedAt = time.Now().UTC()
	err = s.repo.SaveRunState(ctx, run, state, nil)
	return run, err
}

type FailureRequest struct {
	Type          domain.FailureType `json:"type"`
	DurationHours int64              `json:"duration_hours"`
	Severity      float64            `json:"severity"`
	SystemID      string             `json:"system_id"`
}

func (s *Service) ApplyFailure(ctx context.Context, id string, req FailureRequest) error {
	run, state, engine, events, err := s.engine(ctx, id)
	if err != nil {
		return err
	}
	switch req.Type {
	case domain.DustStormFailure:
		err = engine.StartDustStorm(ctx, req.DurationHours, req.Severity)
	case domain.SystemFailure:
		err = engine.FailSystem(ctx, req.SystemID)
	case domain.DegradationFailure:
		err = engine.DegradeSystem(ctx, req.SystemID, req.Severity)
	default:
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	run.UpdatedAt = time.Now().UTC()
	return s.repo.SaveRunState(ctx, run, state, *events)
}
func (s *Service) RecoverSystem(ctx context.Context, id string) error {
	system, err := s.repo.GetSystem(ctx, id)
	if err != nil {
		return err
	}
	latest, err := s.repo.LatestRun(ctx, system.ColonyID)
	if err != nil {
		return err
	}
	run, state, engine, events, err := s.engine(ctx, latest.ID)
	if err != nil {
		return err
	}
	if err = engine.RecoverSystem(ctx, id); err != nil {
		return err
	}
	run.UpdatedAt = time.Now().UTC()
	return s.repo.SaveRunState(ctx, run, state, *events)
}
func (s *Service) ListEvents(ctx context.Context, id string) ([]event.Event, error) {
	if _, err := s.repo.GetRun(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListEvents(ctx, id)
}
func (s *Service) CreateSnapshot(ctx context.Context, id string) (storage.Snapshot, error) {
	run, err := s.repo.GetRun(ctx, id)
	if err != nil {
		return storage.Snapshot{}, err
	}
	state, err := s.repo.LoadState(ctx, id)
	if err != nil {
		return storage.Snapshot{}, err
	}
	snap := storage.Snapshot{ID: uuid.NewString(), SimulationID: run.ID, VirtualTime: state.VirtualTime, State: *state, CreatedAt: time.Now().UTC()}
	if err = s.repo.CreateSnapshot(ctx, snap); err != nil {
		return storage.Snapshot{}, err
	}
	return snap, nil
}
func (s *Service) ListSnapshots(ctx context.Context, id string) ([]storage.Snapshot, error) {
	if _, err := s.repo.GetRun(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.ListSnapshots(ctx, id)
}

func (s *Service) engine(ctx context.Context, id string) (domain.SimulationRun, *domain.State, *simulation.Engine, *[]event.Event, error) {
	run, err := s.repo.GetRun(ctx, id)
	if err != nil {
		return run, nil, nil, nil, err
	}
	state, err := s.repo.LoadState(ctx, id)
	if err != nil {
		return run, nil, nil, nil, err
	}
	bus := event.NewMemoryBus()
	collected := []event.Event{}
	types := []event.Type{event.SimulationStarted, event.SimulationStopped, event.ResourceProduced, event.ResourceConsumed, event.ResourceLow, event.SystemDegraded, event.SystemFailed, event.SystemRecovered, event.DustStormStarted, event.DustStormEnded, event.EnergyAllocated}
	for _, typ := range types {
		bus.Subscribe(typ, func(_ context.Context, e event.Event) error {
			collected = append(collected, e)
			if e.Type == event.ResourceLow || e.Type == event.SystemFailed {
				s.logger.WarnContext(ctx, strings.ToLower(string(e.Type)), "simulation_id", e.SimulationID, "colony_id", e.ColonyID, "virtual_time", e.VirtualTime, "data", e.Data)
			}
			return nil
		})
	}
	engine := simulation.New(run.ID, run.ColonyID, state, bus, scheduler.Priority{})
	return run, state, engine, &collected, nil
}

func defaults(colonyID string) ([]*domain.System, []*domain.Resource) {
	newSystem := func(name string, typ domain.SystemType, p int, required, minimum, output float64) *domain.System {
		return &domain.System{ID: uuid.NewString(), ColonyID: colonyID, Name: name, Type: typ, Status: domain.Healthy, Priority: p, RequiredEnergy: required, MinimumRequiredEnergy: minimum, MaxOutput: output, Efficiency: 1, Health: 1}
	}
	systems := []*domain.System{newSystem("Solar Farm", domain.SolarFarm, 100, 0, 0, 600), newSystem("Power Grid", domain.PowerGrid, 110, 20, 10, 0), newSystem("Oxygen Plant", domain.OxygenPlant, 100, 300, 200, 120), newSystem("Water Recycler", domain.WaterRecycler, 90, 200, 100, 80), newSystem("Habitat", domain.Habitat, 100, 200, 150, 0)}
	resources := []*domain.Resource{{Type: domain.Energy, CurrentAmount: 1000, Capacity: 2000, LowThreshold: 200}, {Type: domain.Oxygen, CurrentAmount: 1000, Capacity: 2000, LowThreshold: 100}, {Type: domain.Water, CurrentAmount: 1000, Capacity: 2000, LowThreshold: 100}}
	return systems, resources
}
