package storage

import (
	"context"
	"errors"
	"time"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/dmitryapareev/marsgrid/internal/event"
)

var ErrNotFound = errors.New("not found")

type Snapshot struct {
	ID           string       `json:"id"`
	SimulationID string       `json:"simulation_id"`
	VirtualTime  int64        `json:"virtual_time_hours"`
	State        domain.State `json:"state"`
	CreatedAt    time.Time    `json:"created_at"`
}

type Repository interface {
	CreateColony(context.Context, domain.Colony, []*domain.System, []*domain.Resource) error
	ListColonies(context.Context) ([]domain.Colony, error)
	GetColony(context.Context, string) (domain.Colony, error)
	ListSystems(context.Context, string) ([]domain.System, error)
	ListResources(context.Context, string) ([]domain.Resource, error)
	GetSystem(context.Context, string) (domain.System, error)
	LatestRun(context.Context, string) (domain.SimulationRun, error)
	CreateRun(context.Context, domain.SimulationRun) error
	GetRun(context.Context, string) (domain.SimulationRun, error)
	LoadState(context.Context, string) (*domain.State, error)
	SaveRunState(context.Context, domain.SimulationRun, *domain.State, []event.Event) error
	ListEvents(context.Context, string) ([]event.Event, error)
	CreateSnapshot(context.Context, Snapshot) error
	ListSnapshots(context.Context, string) ([]Snapshot, error)
}
