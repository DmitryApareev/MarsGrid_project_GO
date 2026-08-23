package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/dmitryapareev/marsgrid/internal/event"
	"github.com/dmitryapareev/marsgrid/internal/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) CreateColony(ctx context.Context, c domain.Colony, systems []*domain.System, resources []*domain.Resource) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "INSERT INTO colonies(id,name,created_at) VALUES($1,$2,$3)", c.ID, c.Name, c.CreatedAt); err != nil {
		return err
	}
	for _, s := range systems {
		_, err = tx.Exec(ctx, `INSERT INTO systems(id,colony_id,name,type,status,priority,required_energy,minimum_required_energy,allocated_energy,max_output,efficiency,health) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, s.ID, c.ID, s.Name, s.Type, s.Status, s.Priority, s.RequiredEnergy, s.MinimumRequiredEnergy, s.AllocatedEnergy, s.MaxOutput, s.Efficiency, s.Health)
		if err != nil {
			return err
		}
	}
	for _, v := range resources {
		_, err = tx.Exec(ctx, `INSERT INTO resources(colony_id,type,current_amount,capacity,low_threshold,production_rate,consumption_rate) VALUES($1,$2,$3,$4,$5,$6,$7)`, c.ID, v.Type, v.CurrentAmount, v.Capacity, v.LowThreshold, v.ProductionRate, v.ConsumptionRate)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (r *Repository) ListColonies(ctx context.Context) ([]domain.Colony, error) {
	rows, err := r.pool.Query(ctx, "SELECT id,name,created_at FROM colonies ORDER BY created_at,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Colony])
}
func (r *Repository) GetColony(ctx context.Context, id string) (domain.Colony, error) {
	var c domain.Colony
	err := r.pool.QueryRow(ctx, "SELECT id,name,created_at FROM colonies WHERE id=$1", id).Scan(&c.ID, &c.Name, &c.CreatedAt)
	return c, notFound(err)
}
func (r *Repository) ListSystems(ctx context.Context, colonyID string) ([]domain.System, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,colony_id,name,type,status,priority,required_energy,minimum_required_energy,allocated_energy,max_output,efficiency,health FROM systems WHERE colony_id=$1 ORDER BY priority DESC,id`, colonyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.System])
}
func (r *Repository) ListResources(ctx context.Context, colonyID string) ([]domain.Resource, error) {
	rows, err := r.pool.Query(ctx, `SELECT type,current_amount,capacity,low_threshold,production_rate,consumption_rate FROM resources WHERE colony_id=$1 ORDER BY type`, colonyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Resource])
}
func (r *Repository) GetSystem(ctx context.Context, id string) (domain.System, error) {
	var s domain.System
	err := r.pool.QueryRow(ctx, `SELECT id,colony_id,name,type,status,priority,required_energy,minimum_required_energy,allocated_energy,max_output,efficiency,health FROM systems WHERE id=$1`, id).Scan(&s.ID, &s.ColonyID, &s.Name, &s.Type, &s.Status, &s.Priority, &s.RequiredEnergy, &s.MinimumRequiredEnergy, &s.AllocatedEnergy, &s.MaxOutput, &s.Efficiency, &s.Health)
	return s, notFound(err)
}
func (r *Repository) LatestRun(ctx context.Context, colonyID string) (domain.SimulationRun, error) {
	var v domain.SimulationRun
	err := r.pool.QueryRow(ctx, `SELECT id,colony_id,status,virtual_time_hours,created_at,updated_at FROM simulation_runs WHERE colony_id=$1 ORDER BY created_at DESC,id DESC LIMIT 1`, colonyID).Scan(&v.ID, &v.ColonyID, &v.Status, &v.VirtualTime, &v.CreatedAt, &v.UpdatedAt)
	return v, notFound(err)
}
func (r *Repository) CreateRun(ctx context.Context, run domain.SimulationRun) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO simulation_runs(id,colony_id,status,virtual_time_hours,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6)`, run.ID, run.ColonyID, run.Status, run.VirtualTime, run.CreatedAt, run.UpdatedAt)
	return err
}
func (r *Repository) GetRun(ctx context.Context, id string) (domain.SimulationRun, error) {
	var v domain.SimulationRun
	err := r.pool.QueryRow(ctx, `SELECT id,colony_id,status,virtual_time_hours,created_at,updated_at FROM simulation_runs WHERE id=$1`, id).Scan(&v.ID, &v.ColonyID, &v.Status, &v.VirtualTime, &v.CreatedAt, &v.UpdatedAt)
	return v, notFound(err)
}
func (r *Repository) LoadState(ctx context.Context, runID string) (*domain.State, error) {
	run, err := r.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	systems, err := r.ListSystems(ctx, run.ColonyID)
	if err != nil {
		return nil, err
	}
	resources, err := r.ListResources(ctx, run.ColonyID)
	if err != nil {
		return nil, err
	}
	state := &domain.State{VirtualTime: run.VirtualTime, Systems: map[string]*domain.System{}, Resources: map[domain.ResourceType]*domain.Resource{}, ActiveFailures: map[string]domain.ActiveFailure{}}
	for i := range systems {
		s := systems[i]
		state.Systems[s.ID] = &s
	}
	for i := range resources {
		v := resources[i]
		state.Resources[v.Type] = &v
	}
	var raw []byte
	if err = r.pool.QueryRow(ctx, "SELECT active_failures FROM simulation_runs WHERE id=$1", runID).Scan(&raw); err != nil {
		return nil, err
	}
	if len(raw) > 0 {
		if err = json.Unmarshal(raw, &state.ActiveFailures); err != nil {
			return nil, fmt.Errorf("decode failures: %w", err)
		}
	}
	return state, nil
}
func (r *Repository) SaveRunState(ctx context.Context, run domain.SimulationRun, state *domain.State, events []event.Event) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	failures, err := json.Marshal(state.ActiveFailures)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `UPDATE simulation_runs SET status=$2,virtual_time_hours=$3,active_failures=$4,updated_at=$5 WHERE id=$1`, run.ID, run.Status, state.VirtualTime, failures, run.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return storage.ErrNotFound
	}
	for _, s := range state.Systems {
		_, err = tx.Exec(ctx, `UPDATE systems SET status=$2,allocated_energy=$3,efficiency=$4,health=$5 WHERE id=$1`, s.ID, s.Status, s.AllocatedEnergy, s.Efficiency, s.Health)
		if err != nil {
			return err
		}
	}
	for _, v := range state.Resources {
		_, err = tx.Exec(ctx, `UPDATE resources SET current_amount=$3,production_rate=$4,consumption_rate=$5 WHERE colony_id=$1 AND type=$2`, run.ColonyID, v.Type, v.CurrentAmount, v.ProductionRate, v.ConsumptionRate)
		if err != nil {
			return err
		}
	}
	for _, e := range events {
		data, _ := json.Marshal(e.Data)
		_, err = tx.Exec(ctx, `INSERT INTO simulation_events(id,simulation_id,colony_id,type,virtual_time_hours,occurred_at,data) VALUES($1,$2,$3,$4,$5,$6,$7)`, e.ID, e.SimulationID, e.ColonyID, e.Type, e.VirtualTime, e.OccurredAt, data)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (r *Repository) ListEvents(ctx context.Context, id string) ([]event.Event, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,type,simulation_id,colony_id,virtual_time_hours,occurred_at,data FROM simulation_events WHERE simulation_id=$1 ORDER BY virtual_time_hours,occurred_at,id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []event.Event{}
	for rows.Next() {
		var e event.Event
		var raw []byte
		if err = rows.Scan(&e.ID, &e.Type, &e.SimulationID, &e.ColonyID, &e.VirtualTime, &e.OccurredAt, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &e.Data); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
func (r *Repository) CreateSnapshot(ctx context.Context, s storage.Snapshot) error {
	raw, err := json.Marshal(s.State)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO snapshots(id,simulation_id,virtual_time_hours,state,created_at) VALUES($1,$2,$3,$4,$5)`, s.ID, s.SimulationID, s.VirtualTime, raw, s.CreatedAt)
	return err
}
func (r *Repository) ListSnapshots(ctx context.Context, id string) ([]storage.Snapshot, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,simulation_id,virtual_time_hours,state,created_at FROM snapshots WHERE simulation_id=$1 ORDER BY created_at DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []storage.Snapshot{}
	for rows.Next() {
		var s storage.Snapshot
		var raw []byte
		if err = rows.Scan(&s.ID, &s.SimulationID, &s.VirtualTime, &raw, &s.CreatedAt); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &s.State); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return storage.ErrNotFound
	}
	return err
}
