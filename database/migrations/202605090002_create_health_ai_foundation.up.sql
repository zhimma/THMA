CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS ai_prompt_templates (
    id VARCHAR(64) PRIMARY KEY,
    code VARCHAR(120) NOT NULL,
    version VARCHAR(60) NOT NULL,
    locale VARCHAR(20) NOT NULL DEFAULT 'zh-CN',
    task_type VARCHAR(80) NOT NULL,
    content TEXT NOT NULL,
    input_schema JSONB NOT NULL DEFAULT '{}'::jsonb,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_prompt_templates_status CHECK (status IN ('draft', 'active', 'disabled'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_prompt_templates_code_version ON ai_prompt_templates(code, version);
CREATE INDEX IF NOT EXISTS idx_ai_prompt_templates_task_type ON ai_prompt_templates(task_type);
CREATE INDEX IF NOT EXISTS idx_ai_prompt_templates_status ON ai_prompt_templates(status);
CREATE INDEX IF NOT EXISTS idx_ai_prompt_templates_deleted_at ON ai_prompt_templates(deleted_at);

CREATE TABLE IF NOT EXISTS ai_schema_contracts (
    id VARCHAR(64) PRIMARY KEY,
    code VARCHAR(120) NOT NULL,
    version VARCHAR(60) NOT NULL,
    schema JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_schema_contracts_status CHECK (status IN ('draft', 'active', 'disabled'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_schema_contracts_code_version ON ai_schema_contracts(code, version);
CREATE INDEX IF NOT EXISTS idx_ai_schema_contracts_status ON ai_schema_contracts(status);
CREATE INDEX IF NOT EXISTS idx_ai_schema_contracts_deleted_at ON ai_schema_contracts(deleted_at);

CREATE TABLE IF NOT EXISTS ai_flow_definitions (
    id VARCHAR(64) PRIMARY KEY,
    code VARCHAR(120) NOT NULL UNIQUE,
    flow_type VARCHAR(80) NOT NULL,
    version VARCHAR(60) NOT NULL,
    engine VARCHAR(60) NOT NULL DEFAULT 'eino',
    prompt_codes JSONB NOT NULL DEFAULT '[]'::jsonb,
    schema_codes JSONB NOT NULL DEFAULT '[]'::jsonb,
    context_policy JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_flow_definitions_status CHECK (status IN ('draft', 'active', 'disabled'))
);

CREATE INDEX IF NOT EXISTS idx_ai_flow_definitions_flow_type ON ai_flow_definitions(flow_type);
CREATE INDEX IF NOT EXISTS idx_ai_flow_definitions_status ON ai_flow_definitions(status);
CREATE INDEX IF NOT EXISTS idx_ai_flow_definitions_deleted_at ON ai_flow_definitions(deleted_at);

CREATE TABLE IF NOT EXISTS ai_flow_runs (
    id VARCHAR(64) PRIMARY KEY,
    trace_id VARCHAR(80) NOT NULL UNIQUE,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    flow_code VARCHAR(120) NOT NULL,
    flow_type VARCHAR(80) NOT NULL,
    flow_version VARCHAR(60) NOT NULL,
    status VARCHAR(30) NOT NULL,
    input_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    context_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    output_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    error TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_flow_runs_status CHECK (status IN ('processing', 'succeeded', 'failed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_ai_flow_runs_user_id ON ai_flow_runs(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_flow_runs_flow_code ON ai_flow_runs(flow_code);
CREATE INDEX IF NOT EXISTS idx_ai_flow_runs_flow_type ON ai_flow_runs(flow_type);
CREATE INDEX IF NOT EXISTS idx_ai_flow_runs_status ON ai_flow_runs(status);
CREATE INDEX IF NOT EXISTS idx_ai_flow_runs_deleted_at ON ai_flow_runs(deleted_at);

CREATE TABLE IF NOT EXISTS model_call_logs (
    id VARCHAR(64) PRIMARY KEY,
    trace_id VARCHAR(80) NOT NULL,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    task_type VARCHAR(80) NOT NULL,
    provider VARCHAR(60) NOT NULL,
    model VARCHAR(120) NOT NULL,
    prompt_code VARCHAR(120) NOT NULL DEFAULT '',
    prompt_version VARCHAR(60) NOT NULL DEFAULT '',
    input_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    output_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    prompt_tokens INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    latency_ms BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL,
    error TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_model_call_logs_status CHECK (status IN ('processing', 'succeeded', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_model_call_logs_trace_id ON model_call_logs(trace_id);
CREATE INDEX IF NOT EXISTS idx_model_call_logs_user_id ON model_call_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_model_call_logs_task_type ON model_call_logs(task_type);
CREATE INDEX IF NOT EXISTS idx_model_call_logs_status ON model_call_logs(status);
CREATE INDEX IF NOT EXISTS idx_model_call_logs_deleted_at ON model_call_logs(deleted_at);

CREATE TABLE IF NOT EXISTS rag_corpora (
    id VARCHAR(64) PRIMARY KEY,
    code VARCHAR(120) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    scope VARCHAR(30) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_rag_corpora_scope CHECK (scope IN ('public', 'personal', 'org'))
);

CREATE INDEX IF NOT EXISTS idx_rag_corpora_scope ON rag_corpora(scope);
CREATE INDEX IF NOT EXISTS idx_rag_corpora_deleted_at ON rag_corpora(deleted_at);

CREATE TABLE IF NOT EXISTS rag_documents (
    id VARCHAR(64) PRIMARY KEY,
    corpus_id VARCHAR(64) NOT NULL REFERENCES rag_corpora(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL DEFAULT '',
    family_member_id VARCHAR(64) NOT NULL DEFAULT '',
    title VARCHAR(240) NOT NULL,
    source_type VARCHAR(60) NOT NULL,
    source_id VARCHAR(64) NOT NULL DEFAULT '',
    content_hash VARCHAR(80) NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_rag_documents_corpus_id ON rag_documents(corpus_id);
CREATE INDEX IF NOT EXISTS idx_rag_documents_user_id ON rag_documents(user_id);
CREATE INDEX IF NOT EXISTS idx_rag_documents_family_member_id ON rag_documents(family_member_id);
CREATE INDEX IF NOT EXISTS idx_rag_documents_source_id ON rag_documents(source_id);
CREATE INDEX IF NOT EXISTS idx_rag_documents_content_hash ON rag_documents(content_hash);
CREATE INDEX IF NOT EXISTS idx_rag_documents_deleted_at ON rag_documents(deleted_at);

CREATE TABLE IF NOT EXISTS rag_chunks (
    id VARCHAR(64) PRIMARY KEY,
    corpus_id VARCHAR(64) NOT NULL REFERENCES rag_corpora(id) ON DELETE CASCADE,
    document_id VARCHAR(64) NOT NULL REFERENCES rag_documents(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL DEFAULT '',
    family_member_id VARCHAR(64) NOT NULL DEFAULT '',
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL,
    embedding VECTOR(1536),
    embedding_model VARCHAR(120) NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_rag_chunks_corpus_id ON rag_chunks(corpus_id);
CREATE INDEX IF NOT EXISTS idx_rag_chunks_document_id ON rag_chunks(document_id);
CREATE INDEX IF NOT EXISTS idx_rag_chunks_user_id ON rag_chunks(user_id);
CREATE INDEX IF NOT EXISTS idx_rag_chunks_family_member_id ON rag_chunks(family_member_id);
CREATE INDEX IF NOT EXISTS idx_rag_chunks_deleted_at ON rag_chunks(deleted_at);
CREATE INDEX IF NOT EXISTS idx_rag_chunks_embedding ON rag_chunks USING hnsw (embedding vector_cosine_ops);

CREATE TABLE IF NOT EXISTS health_memory_items (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    memory_type VARCHAR(60) NOT NULL,
    content TEXT NOT NULL,
    evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
    confidence NUMERIC(5,4) NOT NULL DEFAULT 0,
    source_type VARCHAR(60) NOT NULL,
    source_id VARCHAR(64) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    valid_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    valid_to TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_health_memory_items_status CHECK (status IN ('active', 'superseded', 'revoked'))
);

CREATE INDEX IF NOT EXISTS idx_health_memory_items_user_id ON health_memory_items(user_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_items_family_member_id ON health_memory_items(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_items_memory_type ON health_memory_items(memory_type);
CREATE INDEX IF NOT EXISTS idx_health_memory_items_source_id ON health_memory_items(source_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_items_status ON health_memory_items(status);
CREATE INDEX IF NOT EXISTS idx_health_memory_items_deleted_at ON health_memory_items(deleted_at);

CREATE TABLE IF NOT EXISTS health_memory_candidates (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_member_id VARCHAR(64) NULL REFERENCES family_members(id) ON DELETE SET NULL,
    memory_type VARCHAR(60) NOT NULL,
    content TEXT NOT NULL,
    evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
    confidence NUMERIC(5,4) NOT NULL DEFAULT 0,
    source_type VARCHAR(60) NOT NULL,
    source_id VARCHAR(64) NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    reviewed_by VARCHAR(64) NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_health_memory_candidates_status CHECK (status IN ('pending', 'promoted', 'rejected'))
);

CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_user_id ON health_memory_candidates(user_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_family_member_id ON health_memory_candidates(family_member_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_memory_type ON health_memory_candidates(memory_type);
CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_source_id ON health_memory_candidates(source_id);
CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_status ON health_memory_candidates(status);
CREATE INDEX IF NOT EXISTS idx_health_memory_candidates_deleted_at ON health_memory_candidates(deleted_at);

CREATE TABLE IF NOT EXISTS ai_evaluation_samples (
    id VARCHAR(64) PRIMARY KEY,
    trace_id VARCHAR(80) NOT NULL,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_type VARCHAR(80) NOT NULL,
    input_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    output_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    expected_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    review_status VARCHAR(30) NOT NULL DEFAULT 'pending',
    reviewer_id VARCHAR(64) NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT chk_ai_evaluation_samples_review_status CHECK (review_status IN ('pending', 'accepted', 'rejected', 'fixed'))
);

CREATE INDEX IF NOT EXISTS idx_ai_evaluation_samples_trace_id ON ai_evaluation_samples(trace_id);
CREATE INDEX IF NOT EXISTS idx_ai_evaluation_samples_user_id ON ai_evaluation_samples(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_evaluation_samples_task_type ON ai_evaluation_samples(task_type);
CREATE INDEX IF NOT EXISTS idx_ai_evaluation_samples_review_status ON ai_evaluation_samples(review_status);
CREATE INDEX IF NOT EXISTS idx_ai_evaluation_samples_deleted_at ON ai_evaluation_samples(deleted_at);
