package domain

import "time"

type ResourceType string

const (
	Energy ResourceType = "energy"
	Oxygen ResourceType = "oxygen"
	Water  ResourceType = "water"
)

type SystemType string

const (
	SolarFarm     SystemType = "solar_farm"
	PowerGrid     SystemType = "power_grid"
	OxygenPlant   SystemType = "oxygen_plant"
	WaterRecycler SystemType = "water_recycler"
	Habitat       SystemType = "habitat"
)

type SystemStatus string

const (
	Healthy  SystemStatus = "healthy"
	Degraded SystemStatus = "degraded"
	Failed   SystemStatus = "failed"
	Offline  SystemStatus = "offline"
)

type System struct {
	ID                    string       `json:"id"`
	ColonyID              string       `json:"colony_id,omitempty"`
	Name                  string       `json:"name"`
	Type                  SystemType   `json:"type"`
	Status                SystemStatus `json:"status"`
	Priority              int          `json:"priority"`
	RequiredEnergy        float64      `json:"required_energy"`
	MinimumRequiredEnergy float64      `json:"minimum_required_energy"`
	AllocatedEnergy       float64      `json:"allocated_energy"`
	MaxOutput             float64      `json:"max_output"`
	Efficiency            float64      `json:"efficiency"`
	Health                float64      `json:"health"`
}

func (s System) EffectiveRatio() float64 {
	if s.Status == Failed || s.Status == Offline || s.Health <= 0 {
		return 0
	}
	ratio := s.Efficiency * s.Health
	if s.RequiredEnergy > 0 {
		ratio *= s.AllocatedEnergy / s.RequiredEnergy
	}
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

type Resource struct {
	Type            ResourceType `json:"type"`
	CurrentAmount   float64      `json:"current_amount"`
	Capacity        float64      `json:"capacity"`
	LowThreshold    float64      `json:"low_threshold"`
	ProductionRate  float64      `json:"production_rate"`
	ConsumptionRate float64      `json:"consumption_rate"`
}

type Colony struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type RunStatus string

const (
	RunCreated RunStatus = "created"
	RunRunning RunStatus = "running"
	RunPaused  RunStatus = "paused"
	RunStopped RunStatus = "stopped"
)

type SimulationRun struct {
	ID          string    `json:"id"`
	ColonyID    string    `json:"colony_id"`
	Status      RunStatus `json:"status"`
	VirtualTime int64     `json:"virtual_time_hours"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FailureType string

const (
	DustStormFailure   FailureType = "dust_storm"
	SystemFailure      FailureType = "system_failure"
	DegradationFailure FailureType = "degradation"
)

type ActiveFailure struct {
	ID       string      `json:"id"`
	Type     FailureType `json:"type"`
	SystemID string      `json:"system_id,omitempty"`
	Severity float64     `json:"severity"`
	EndsAt   int64       `json:"ends_at,omitempty"`
}

type State struct {
	VirtualTime    int64                      `json:"virtual_time_hours"`
	Systems        map[string]*System         `json:"systems"`
	Resources      map[ResourceType]*Resource `json:"resources"`
	ActiveFailures map[string]ActiveFailure   `json:"active_failures"`
}
