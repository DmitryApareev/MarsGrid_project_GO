CREATE TABLE colonies (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (length(trim(name)) > 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE systems (
    id uuid PRIMARY KEY,
    colony_id uuid NOT NULL REFERENCES colonies(id) ON DELETE CASCADE,
    name text NOT NULL,
    type text NOT NULL,
    status text NOT NULL,
    priority integer NOT NULL,
    required_energy double precision NOT NULL CHECK (required_energy >= 0),
    minimum_required_energy double precision NOT NULL CHECK (minimum_required_energy >= 0),
    allocated_energy double precision NOT NULL CHECK (allocated_energy >= 0),
    max_output double precision NOT NULL CHECK (max_output >= 0),
    efficiency double precision NOT NULL CHECK (efficiency BETWEEN 0 AND 1),
    health double precision NOT NULL CHECK (health BETWEEN 0 AND 1)
);
CREATE INDEX systems_colony_idx ON systems(colony_id);

CREATE TABLE resources (
    colony_id uuid NOT NULL REFERENCES colonies(id) ON DELETE CASCADE,
    type text NOT NULL,
    current_amount double precision NOT NULL CHECK (current_amount >= 0),
    capacity double precision NOT NULL CHECK (capacity > 0),
    low_threshold double precision NOT NULL CHECK (low_threshold >= 0),
    production_rate double precision NOT NULL DEFAULT 0,
    consumption_rate double precision NOT NULL DEFAULT 0,
    PRIMARY KEY (colony_id, type),
    CHECK (current_amount <= capacity)
);

CREATE TABLE simulation_runs (
    id uuid PRIMARY KEY,
    colony_id uuid NOT NULL REFERENCES colonies(id) ON DELETE CASCADE,
    status text NOT NULL,
    virtual_time_hours bigint NOT NULL DEFAULT 0 CHECK (virtual_time_hours >= 0),
    active_failures jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX simulation_runs_colony_idx ON simulation_runs(colony_id);

CREATE TABLE simulation_events (
    id uuid PRIMARY KEY,
    simulation_id uuid NOT NULL REFERENCES simulation_runs(id) ON DELETE CASCADE,
    colony_id uuid NOT NULL REFERENCES colonies(id) ON DELETE CASCADE,
    type text NOT NULL,
    virtual_time_hours bigint NOT NULL,
    occurred_at timestamptz NOT NULL,
    data jsonb NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX simulation_events_run_time_idx ON simulation_events(simulation_id, virtual_time_hours, occurred_at);

CREATE TABLE snapshots (
    id uuid PRIMARY KEY,
    simulation_id uuid NOT NULL REFERENCES simulation_runs(id) ON DELETE CASCADE,
    virtual_time_hours bigint NOT NULL,
    state jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX snapshots_run_created_idx ON snapshots(simulation_id, created_at DESC);
