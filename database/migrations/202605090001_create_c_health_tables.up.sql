CREATE TABLE IF NOT EXISTS user_phone_profiles (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    phone VARCHAR(32) NOT NULL UNIQUE,
    nickname VARCHAR(120) NOT NULL DEFAULT '',
    avatar_url TEXT NOT NULL DEFAULT '',
    last_login_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_user_phone_profiles_deleted_at ON user_phone_profiles(deleted_at);

CREATE TABLE IF NOT EXISTS family_members (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    relationship VARCHAR(60) NOT NULL DEFAULT 'self',
    gender VARCHAR(20) NOT NULL DEFAULT '',
    birth_date DATE NULL,
    phone VARCHAR(32) NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_family_members_user_id ON family_members(user_id);
CREATE INDEX IF NOT EXISTS idx_family_members_deleted_at ON family_members(deleted_at);

CREATE TABLE IF NOT EXISTS health_source_materials (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    source_type VARCHAR(30) NOT NULL,
    title VARCHAR(200) NOT NULL DEFAULT '',
    text_content TEXT NOT NULL DEFAULT '',
    storage_disk VARCHAR(60) NOT NULL DEFAULT '',
    storage_path TEXT NOT NULL DEFAULT '',
    storage_url TEXT NOT NULL DEFAULT '',
    original_filename VARCHAR(255) NOT NULL DEFAULT '',
    content_type VARCHAR(120) NOT NULL DEFAULT '',
    file_size BIGINT NOT NULL DEFAULT 0,
    parse_status VARCHAR(30) NOT NULL DEFAULT 'pending',
    parse_error TEXT NOT NULL DEFAULT '',
    parsed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_health_source_materials_source_type CHECK (source_type IN ('text', 'upload')),
    CONSTRAINT chk_health_source_materials_parse_status CHECK (parse_status IN ('pending', 'processing', 'succeeded', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_health_source_materials_user_id ON health_source_materials(user_id);
CREATE INDEX IF NOT EXISTS idx_health_source_materials_family_member_id ON health_source_materials(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_source_materials_parse_status ON health_source_materials(parse_status);
CREATE INDEX IF NOT EXISTS idx_health_source_materials_deleted_at ON health_source_materials(deleted_at);

CREATE TABLE IF NOT EXISTS material_parse_results (
    id VARCHAR(64) PRIMARY KEY,
    material_id VARCHAR(64) NOT NULL REFERENCES health_source_materials(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    prompt_version VARCHAR(60) NOT NULL,
    provider VARCHAR(60) NOT NULL,
    model VARCHAR(120) NOT NULL,
    status VARCHAR(30) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    extracted_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_output TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_material_parse_results_status CHECK (status IN ('succeeded', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_material_parse_results_material_id ON material_parse_results(material_id);
CREATE INDEX IF NOT EXISTS idx_material_parse_results_user_id ON material_parse_results(user_id);
CREATE INDEX IF NOT EXISTS idx_material_parse_results_deleted_at ON material_parse_results(deleted_at);

CREATE TABLE IF NOT EXISTS medical_documents (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    document_type VARCHAR(60) NOT NULL DEFAULT 'report',
    title VARCHAR(200) NOT NULL,
    document_date DATE NULL,
    issuer VARCHAR(200) NOT NULL DEFAULT '',
    storage_disk VARCHAR(60) NOT NULL DEFAULT '',
    storage_path TEXT NOT NULL DEFAULT '',
    storage_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_medical_documents_user_id ON medical_documents(user_id);
CREATE INDEX IF NOT EXISTS idx_medical_documents_family_member_id ON medical_documents(family_member_id);
CREATE INDEX IF NOT EXISTS idx_medical_documents_deleted_at ON medical_documents(deleted_at);

CREATE TABLE IF NOT EXISTS ai_task_logs (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    task_type VARCHAR(60) NOT NULL,
    prompt_version VARCHAR(60) NOT NULL,
    provider VARCHAR(60) NOT NULL,
    model VARCHAR(120) NOT NULL,
    status VARCHAR(30) NOT NULL,
    input TEXT NOT NULL DEFAULT '',
    output TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_task_logs_status CHECK (status IN ('processing', 'succeeded', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_ai_task_logs_user_id ON ai_task_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_task_logs_material_id ON ai_task_logs(material_id);
CREATE INDEX IF NOT EXISTS idx_ai_task_logs_deleted_at ON ai_task_logs(deleted_at);

CREATE TABLE IF NOT EXISTS health_semantic_summaries (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    summary TEXT NOT NULL,
    tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_health_semantic_summaries_user_id ON health_semantic_summaries(user_id);
CREATE INDEX IF NOT EXISTS idx_health_semantic_summaries_family_member_id ON health_semantic_summaries(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_semantic_summaries_deleted_at ON health_semantic_summaries(deleted_at);

CREATE TABLE IF NOT EXISTS health_concern_items (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    concern_type VARCHAR(60) NOT NULL,
    title VARCHAR(200) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'info',
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_health_concern_items_severity CHECK (severity IN ('info', 'low', 'medium', 'high')),
    CONSTRAINT chk_health_concern_items_status CHECK (status IN ('open', 'resolved', 'ignored'))
);

CREATE INDEX IF NOT EXISTS idx_health_concern_items_user_id ON health_concern_items(user_id);
CREATE INDEX IF NOT EXISTS idx_health_concern_items_family_member_id ON health_concern_items(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_concern_items_deleted_at ON health_concern_items(deleted_at);

CREATE TABLE IF NOT EXISTS archive_drafts (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    parse_result_id VARCHAR(64) NULL REFERENCES material_parse_results(id) ON DELETE SET NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    title VARCHAR(200) NOT NULL,
    category VARCHAR(60) NOT NULL DEFAULT 'lab_report',
    occurred_at TIMESTAMPTZ NULL,
    summary TEXT NOT NULL DEFAULT '',
    draft_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    edited_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    ignored_reason TEXT NOT NULL DEFAULT '',
    confirmed_at TIMESTAMPTZ NULL,
    ignored_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_archive_drafts_status CHECK (status IN ('pending', 'confirmed', 'ignored')),
    CONSTRAINT chk_archive_drafts_category CHECK (category IN ('lab_report', 'diagnosis', 'medication', 'note'))
);

CREATE INDEX IF NOT EXISTS idx_archive_drafts_user_id ON archive_drafts(user_id);
CREATE INDEX IF NOT EXISTS idx_archive_drafts_family_member_id ON archive_drafts(family_member_id);
CREATE INDEX IF NOT EXISTS idx_archive_drafts_material_id ON archive_drafts(material_id);
CREATE INDEX IF NOT EXISTS idx_archive_drafts_status ON archive_drafts(status);
CREATE INDEX IF NOT EXISTS idx_archive_drafts_deleted_at ON archive_drafts(deleted_at);

CREATE TABLE IF NOT EXISTS archive_confirmations (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    draft_id VARCHAR(64) NOT NULL REFERENCES archive_drafts(id) ON DELETE CASCADE,
    action VARCHAR(30) NOT NULL,
    confirmed_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    health_record_id VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_archive_confirmations_action CHECK (action IN ('confirmed', 'edited_confirmed', 'ignored'))
);

CREATE INDEX IF NOT EXISTS idx_archive_confirmations_user_id ON archive_confirmations(user_id);
CREATE INDEX IF NOT EXISTS idx_archive_confirmations_draft_id ON archive_confirmations(draft_id);
CREATE INDEX IF NOT EXISTS idx_archive_confirmations_deleted_at ON archive_confirmations(deleted_at);

CREATE TABLE IF NOT EXISTS health_records (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    draft_id VARCHAR(64) NULL REFERENCES archive_drafts(id) ON DELETE SET NULL,
    material_id VARCHAR(64) NULL REFERENCES health_source_materials(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    category VARCHAR(60) NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    summary TEXT NOT NULL DEFAULT '',
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_health_records_user_id ON health_records(user_id);
CREATE INDEX IF NOT EXISTS idx_health_records_family_member_id ON health_records(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_records_occurred_at ON health_records(occurred_at);
CREATE INDEX IF NOT EXISTS idx_health_records_deleted_at ON health_records(deleted_at);

CREATE TABLE IF NOT EXISTS health_metric_records (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    health_record_id VARCHAR(64) NULL REFERENCES health_records(id) ON DELETE CASCADE,
    metric_code VARCHAR(80) NOT NULL,
    metric_name VARCHAR(120) NOT NULL,
    value NUMERIC(14,4) NOT NULL,
    unit VARCHAR(40) NOT NULL DEFAULT '',
    reference_low NUMERIC(14,4) NULL,
    reference_high NUMERIC(14,4) NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'unknown',
    measured_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_health_metric_records_status CHECK (status IN ('low', 'normal', 'high', 'critical', 'unknown'))
);

CREATE INDEX IF NOT EXISTS idx_health_metric_records_user_metric ON health_metric_records(user_id, metric_code, measured_at);
CREATE INDEX IF NOT EXISTS idx_health_metric_records_family_metric ON health_metric_records(family_member_id, metric_code, measured_at);
CREATE INDEX IF NOT EXISTS idx_health_metric_records_record_id ON health_metric_records(health_record_id);
CREATE INDEX IF NOT EXISTS idx_health_metric_records_deleted_at ON health_metric_records(deleted_at);

CREATE TABLE IF NOT EXISTS health_timeline_events (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    health_record_id VARCHAR(64) NULL REFERENCES health_records(id) ON DELETE CASCADE,
    event_type VARCHAR(60) NOT NULL,
    title VARCHAR(200) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_health_timeline_events_user_time ON health_timeline_events(user_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_health_timeline_events_family_time ON health_timeline_events(family_member_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_health_timeline_events_deleted_at ON health_timeline_events(deleted_at);

CREATE TABLE IF NOT EXISTS risk_alerts (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    health_record_id VARCHAR(64) NULL REFERENCES health_records(id) ON DELETE CASCADE,
    metric_record_id VARCHAR(64) NULL REFERENCES health_metric_records(id) ON DELETE SET NULL,
    risk_type VARCHAR(80) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_risk_alerts_severity CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    CONSTRAINT chk_risk_alerts_status CHECK (status IN ('open', 'resolved', 'ignored'))
);

CREATE INDEX IF NOT EXISTS idx_risk_alerts_user_status ON risk_alerts(user_id, status, triggered_at);
CREATE INDEX IF NOT EXISTS idx_risk_alerts_family_status ON risk_alerts(family_member_id, status, triggered_at);
CREATE INDEX IF NOT EXISTS idx_risk_alerts_deleted_at ON risk_alerts(deleted_at);
