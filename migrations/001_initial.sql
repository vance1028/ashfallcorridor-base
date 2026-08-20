CREATE TABLE IF NOT EXISTS airspace_coordinators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('volcanic_station_operator', 'plume_report_airspace_coordinator', 'quality_reviewer', 'safety_supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ash_advisories (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'active', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES airspace_coordinators(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS volcanic_stations (
    id uuid PRIMARY KEY,
    ash_advisory_id uuid NOT NULL REFERENCES ash_advisories(id) ON DELETE CASCADE,
    code text NOT NULL,
    airspace_lane text NOT NULL,
    required_successes integer NOT NULL CHECK (required_successes > 0),
    completed_installs integer NOT NULL DEFAULT 0 CHECK (completed_installs >= 0),
    UNIQUE (ash_advisory_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    ash_advisory_id uuid NOT NULL REFERENCES ash_advisories(id) ON DELETE CASCADE,
    volcanic_station_id uuid NOT NULL REFERENCES volcanic_stations(id) ON DELETE CASCADE,
    airspace_coordinator_id uuid NOT NULL REFERENCES airspace_coordinators(id),
    status text NOT NULL CHECK (status IN ('queued','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (volcanic_station_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS clearance_jobs (
    id uuid PRIMARY KEY,
    ash_advisory_id uuid NOT NULL REFERENCES ash_advisories(id),
    volcanic_station_id uuid NOT NULL REFERENCES volcanic_stations(id),
    task_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'completed', 'activation_pending', 'accepted', 'in_progress', 'verified', 'rejected', 'archived')),
    completed_at timestamptz,
    accepted_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS runway_events (
    id uuid PRIMARY KEY,
    clearance_job_id uuid NOT NULL REFERENCES clearance_jobs(id) ON DELETE CASCADE,
    from_operator uuid REFERENCES airspace_coordinators(id),
    to_operator uuid NOT NULL REFERENCES airspace_coordinators(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS flight_windows (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS flight_window_items (
    flight_window_id uuid NOT NULL REFERENCES flight_windows(id) ON DELETE CASCADE,
    clearance_job_id uuid NOT NULL REFERENCES clearance_jobs(id),
    PRIMARY KEY (flight_window_id, clearance_job_id)
);

CREATE TABLE IF NOT EXISTS plume_reports (
    id uuid PRIMARY KEY,
    clearance_job_id uuid NOT NULL REFERENCES clearance_jobs(id),
    flight_window_id uuid NOT NULL REFERENCES flight_windows(id),
    recorded_by uuid NOT NULL REFERENCES airspace_coordinators(id),
    status text NOT NULL CHECK (status IN ('pending', 'verified', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (clearance_job_id, flight_window_id)
);

CREATE TABLE IF NOT EXISTS ash_incidents (
    id uuid PRIMARY KEY,
    clearance_job_id uuid NOT NULL REFERENCES clearance_jobs(id),
    kind text NOT NULL CHECK (kind IN ('retask', 'repeat_volcanic_station', 'safety_adjustment', 'close_record')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (clearance_job_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    airspace_coordinator_id uuid REFERENCES airspace_coordinators(id),
    object_type text NOT NULL,
    object_id uuid NOT NULL,
    action text NOT NULL,
    outcome text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key text PRIMARY KEY,
    request_hash text NOT NULL,
    response_code integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS clearance_jobs_ash_advisory_status_idx ON clearance_jobs(ash_advisory_id, status);
CREATE INDEX IF NOT EXISTS clearance_jobs_expiry_idx ON clearance_jobs(status, expires_at);
CREATE INDEX IF NOT EXISTS activation_task_time_idx ON runway_events(clearance_job_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS plume_reports_status_idx ON plume_reports(status, measured_at);
CREATE INDEX IF NOT EXISTS ash_incidents_due_idx ON ash_incidents(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
