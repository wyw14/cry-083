CREATE TABLE tenants (
    id text PRIMARY KEY,
    name text NOT NULL,
    timezone text NOT NULL DEFAULT 'Asia/Shanghai',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE data_sources (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    name text NOT NULL,
    protocol text NOT NULL CHECK (protocol IN ('http','mqtt-local','file')),
    status text NOT NULL CHECK (status IN ('active','paused','disabled')),
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id)
);

CREATE TABLE sensors (
    tenant_id text NOT NULL,
    id text NOT NULL,
    source_id text NOT NULL,
    external_key text NOT NULL,
    name text NOT NULL,
    enabled boolean NOT NULL,
    schema_version integer NOT NULL CHECK (schema_version > 0),
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id),
    UNIQUE (tenant_id,external_key),
    FOREIGN KEY (tenant_id,source_id) REFERENCES data_sources(tenant_id,id)
);

CREATE TABLE sensor_schemas (
    sensor_id text NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    digest text NOT NULL,
    active boolean NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (sensor_id,version)
);
CREATE UNIQUE INDEX sensor_schema_one_active ON sensor_schemas(sensor_id) WHERE active;

CREATE TABLE rule_versions (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    rule_id text NOT NULL,
    version_number integer NOT NULL CHECK (version_number > 0),
    kind text NOT NULL CHECK (kind IN ('missing','duplicate','out_of_order','out_of_range','drift')),
    status text NOT NULL CHECK (status IN ('draft','validated','published','retired')),
    replay_digest text NOT NULL DEFAULT '',
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    published_at timestamptz,
    PRIMARY KEY (tenant_id,id),
    UNIQUE (tenant_id,rule_id,version_number),
    CHECK (status NOT IN ('published','retired') OR replay_digest <> '')
);
CREATE INDEX rule_versions_published ON rule_versions(tenant_id,kind) WHERE status='published';

CREATE TABLE observations (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    source_id text NOT NULL,
    sensor_id text NOT NULL,
    point_key text NOT NULL,
    event_time timestamptz NOT NULL,
    received_at timestamptz NOT NULL,
    result_version integer NOT NULL CHECK (result_version > 0),
    disposition text NOT NULL CHECK (disposition IN ('raw_accepted','marked','quarantined','reprocessed')),
    parent_id text,
    payload jsonb NOT NULL,
    PRIMARY KEY (tenant_id,id),
    FOREIGN KEY (tenant_id,source_id) REFERENCES data_sources(tenant_id,id),
    FOREIGN KEY (tenant_id,sensor_id) REFERENCES sensors(tenant_id,id),
    FOREIGN KEY (tenant_id,parent_id) REFERENCES observations(tenant_id,id),
    CHECK ((result_version = 1 AND parent_id IS NULL) OR (result_version > 1 AND parent_id IS NOT NULL))
);
CREATE INDEX observations_sensor_event ON observations(tenant_id,sensor_id,event_time,id);
CREATE INDEX observations_raw_zone ON observations(tenant_id,received_at,id);

CREATE TABLE quality_scores (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    sensor_id text NOT NULL,
    window_start timestamptz NOT NULL,
    window_end timestamptz NOT NULL,
    watermark timestamptz NOT NULL,
    input_digest text NOT NULL,
    grade text NOT NULL CHECK (grade IN ('healthy','degraded','blocked')),
    score integer NOT NULL CHECK (score BETWEEN 0 AND 100),
    computed_at timestamptz NOT NULL,
    payload jsonb NOT NULL,
    PRIMARY KEY (tenant_id,id),
    FOREIGN KEY (tenant_id,sensor_id) REFERENCES sensors(tenant_id,id),
    CHECK (window_start < window_end),
    CHECK (watermark BETWEEN window_start AND window_end)
);
CREATE INDEX quality_scores_sensor_window ON quality_scores(tenant_id,sensor_id,window_start,window_end);

CREATE TABLE anomaly_verdicts (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    sensor_id text NOT NULL,
    classification text NOT NULL CHECK (classification IN ('business_anomaly','collection_failure','mixed_cause','needs_review')),
    decided_at timestamptz NOT NULL,
    payload jsonb NOT NULL,
    PRIMARY KEY (tenant_id,id),
    FOREIGN KEY (tenant_id,sensor_id) REFERENCES sensors(tenant_id,id)
);

CREATE TABLE quarantine_items (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    observation_id text NOT NULL,
    status text NOT NULL CHECK (status IN ('open','under_review','approved','rejected','reprocessed')),
    reviewer_id text,
    result_version integer NOT NULL CHECK (result_version > 0),
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id),
    FOREIGN KEY (tenant_id,observation_id) REFERENCES observations(tenant_id,id),
    CHECK (status = 'open' OR reviewer_id IS NOT NULL)
);
CREATE INDEX quarantine_work_queue ON quarantine_items(tenant_id,status,updated_at);

CREATE TABLE daily_reports (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    report_day date NOT NULL,
    input_digest text NOT NULL,
    payload jsonb NOT NULL,
    generated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id),
    UNIQUE (tenant_id,report_day)
);

CREATE TABLE consumers (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    name text NOT NULL,
    minimum_score integer NOT NULL CHECK (minimum_score BETWEEN 0 AND 100),
    allow_marked boolean NOT NULL,
    enabled boolean NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id)
);

CREATE TABLE gate_access_records (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text PRIMARY KEY,
    consumer_id text NOT NULL,
    sensor_id text NOT NULL,
    allowed boolean NOT NULL,
    score_id text NOT NULL,
    request_id text NOT NULL,
    payload jsonb NOT NULL,
    requested_at timestamptz NOT NULL
);
CREATE INDEX gate_access_by_consumer ON gate_access_records(tenant_id,consumer_id,requested_at DESC);

CREATE TABLE score_lineage (
    tenant_id text NOT NULL REFERENCES tenants(id),
    score_id text NOT NULL,
    payload jsonb NOT NULL,
    PRIMARY KEY (tenant_id,score_id),
    FOREIGN KEY (tenant_id,score_id) REFERENCES quality_scores(tenant_id,id)
);

CREATE TABLE audit_entries (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    actor_id text NOT NULL,
    source text NOT NULL,
    action text NOT NULL,
    resource_type text NOT NULL,
    resource_id text NOT NULL,
    reason text NOT NULL,
    request_id text NOT NULL,
    occurred_at timestamptz NOT NULL,
    previous_hash text,
    entry_hash text NOT NULL,
    before_state jsonb,
    after_state jsonb,
    PRIMARY KEY (tenant_id,id)
);
CREATE INDEX audit_resource_timeline ON audit_entries(tenant_id,resource_type,resource_id,occurred_at,id);

CREATE TABLE users (
    tenant_id text NOT NULL REFERENCES tenants(id),
    id text NOT NULL,
    email text NOT NULL,
    password_hash bytea NOT NULL,
    enabled boolean NOT NULL,
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant_id,id),
    UNIQUE (tenant_id,email)
);

CREATE TABLE refresh_tokens (
    id text PRIMARY KEY,
    tenant_id text NOT NULL,
    user_id text NOT NULL,
    digest text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    version bigint NOT NULL CHECK (version > 0),
    payload jsonb NOT NULL,
    FOREIGN KEY (tenant_id,user_id) REFERENCES users(tenant_id,id)
);

CREATE TABLE outbox_messages (
    id text PRIMARY KEY,
    tenant_id text NOT NULL REFERENCES tenants(id),
    topic text NOT NULL,
    aggregate_id text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL CHECK (status IN ('pending','sent','dead')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt timestamptz NOT NULL,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL
);
CREATE INDEX outbox_claim ON outbox_messages(status,next_attempt,id) WHERE status='pending';
