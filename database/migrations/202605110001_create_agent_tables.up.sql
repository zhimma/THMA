CREATE TABLE IF NOT EXISTS agent_sessions (
    id VARCHAR(26) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    user_id VARCHAR(64) NOT NULL,
    family_member_id VARCHAR(64) NOT NULL DEFAULT '',
    title VARCHAR(120) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'active'
);

CREATE INDEX IF NOT EXISTS idx_agent_sessions_deleted_at ON agent_sessions (deleted_at);
CREATE INDEX IF NOT EXISTS idx_agent_sessions_family_member_id ON agent_sessions (family_member_id);
CREATE INDEX IF NOT EXISTS idx_agent_sessions_user_status ON agent_sessions (user_id, status);

CREATE TABLE IF NOT EXISTS agent_messages (
    id VARCHAR(26) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    session_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    role VARCHAR(30) NOT NULL,
    content TEXT NOT NULL,
    content_type VARCHAR(30) NOT NULL DEFAULT 'text',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_agent_messages_deleted_at ON agent_messages (deleted_at);
CREATE INDEX IF NOT EXISTS idx_agent_messages_user_id ON agent_messages (user_id);
CREATE INDEX IF NOT EXISTS idx_agent_messages_session_time ON agent_messages (session_id, created_at);

CREATE TABLE IF NOT EXISTS agent_runs (
    id VARCHAR(26) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    trace_id VARCHAR(80) NOT NULL,
    session_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    family_member_id VARCHAR(64) NOT NULL DEFAULT '',
    intent VARCHAR(60) NOT NULL,
    status VARCHAR(30) NOT NULL,
    input JSONB NOT NULL DEFAULT '{}'::jsonb,
    context JSONB NOT NULL DEFAULT '{}'::jsonb,
    output JSONB NOT NULL DEFAULT '{}'::jsonb,
    safety_result JSONB NOT NULL DEFAULT '{}'::jsonb,
    error TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_runs_trace_id ON agent_runs (trace_id);
CREATE INDEX IF NOT EXISTS idx_agent_runs_deleted_at ON agent_runs (deleted_at);
CREATE INDEX IF NOT EXISTS idx_agent_runs_session_id ON agent_runs (session_id);
CREATE INDEX IF NOT EXISTS idx_agent_runs_family_member_id ON agent_runs (family_member_id);
CREATE INDEX IF NOT EXISTS idx_agent_runs_intent ON agent_runs (intent);
CREATE INDEX IF NOT EXISTS idx_agent_runs_started_at ON agent_runs (started_at);
CREATE INDEX IF NOT EXISTS idx_agent_runs_user_status ON agent_runs (user_id, status);

CREATE TABLE IF NOT EXISTS agent_steps (
    id VARCHAR(26) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    run_id VARCHAR(64) NOT NULL,
    step_index INTEGER NOT NULL,
    step_type VARCHAR(60) NOT NULL,
    status VARCHAR(30) NOT NULL,
    input JSONB NOT NULL DEFAULT '{}'::jsonb,
    output JSONB NOT NULL DEFAULT '{}'::jsonb,
    error TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_agent_steps_deleted_at ON agent_steps (deleted_at);
CREATE INDEX IF NOT EXISTS idx_agent_steps_run_index ON agent_steps (run_id, step_index);

CREATE TABLE IF NOT EXISTS agent_tool_calls (
    id VARCHAR(26) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ NULL,
    run_id VARCHAR(64) NOT NULL,
    step_id VARCHAR(64) NOT NULL DEFAULT '',
    tool_name VARCHAR(120) NOT NULL,
    arguments JSONB NOT NULL DEFAULT '{}'::jsonb,
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_agent_tool_calls_deleted_at ON agent_tool_calls (deleted_at);
CREATE INDEX IF NOT EXISTS idx_agent_tool_calls_run_id ON agent_tool_calls (run_id);
CREATE INDEX IF NOT EXISTS idx_agent_tool_calls_step_id ON agent_tool_calls (step_id);
CREATE INDEX IF NOT EXISTS idx_agent_tool_calls_tool_name ON agent_tool_calls (tool_name);
