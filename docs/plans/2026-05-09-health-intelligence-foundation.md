# Health Intelligence Foundation Implementation Plan

> **For Codex:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build the complete backend foundation for C-side health AI, including orchestration, model access, RAG, memory, audit, workflow boundaries, and confirmation-based health records.

**Architecture:** The final orchestrator is a self-owned Health Intelligence Orchestrator. Eino is treated as a replaceable AI flow engine inside it, Temporal is the durable business workflow layer, and PostgreSQL/pgvector stores facts, RAG chunks, memory, prompts, schemas, traces, and evaluation samples.

**Tech Stack:** Go, Gin, GORM, PostgreSQL, pgvector, Redis, Temporal, model service adapters, object storage.

---

## 1. Final Architecture

```text
API / Worker / Console
  -> Health Intelligence Orchestrator
      -> Flow Registry
      -> Context Engine
          -> Structured Fact Query
          -> Health Memory Retriever
          -> Personal RAG Retriever
          -> Public Knowledge Retriever
          -> Conversation Context
      -> Flow Engine
          -> Eino Adapter
          -> Rule Engine
          -> Manual Engine
      -> Model Gateway
          -> LLM
          -> Vision/OCR
          -> Embedding
          -> Rerank
      -> Governance
          -> Prompt Registry
          -> Schema Registry
          -> Output Validator
          -> Safety Guard
          -> Trace Logger
          -> Eval Dataset Builder
      -> Write Boundary
          -> Archive Draft Writer
          -> Memory Candidate Writer
          -> Semantic Summary Writer
          -> AI Trace Writer

Temporal Workflow Layer
  -> ReportAnalysisWorkflow
  -> ArchiveConfirmWorkflow
  -> RiskEvaluateWorkflow
  -> MemoryUpdateWorkflow
  -> ReminderWorkflow
  -> PeriodicReportWorkflow

PostgreSQL / pgvector / Redis / Object Storage
```

## 2. Key ADRs

### ADR-001: Eino is not the final orchestrator

Decision: Build a platform-owned Health Intelligence Orchestrator and hide Eino behind a `FlowEngine` interface.

Rationale: Eino is an AI application framework. It can assemble chains, graphs, tools, and RAG flows, but it should not own health data trust, confirmation boundaries, audit contracts, memory governance, or Temporal workflow state.

Consequence: Replacing Eino, adding LangGraph, or adding a custom flow engine later does not rewrite health services.

### ADR-002: Temporal owns durable business workflows

Decision: Temporal handles long-running workflows, retries, timers, confirmation waits, reminders, periodic reports, and bulk processing.

Rationale: AI chain orchestration and business workflow orchestration are different problems. AI flow engines should run bounded tasks; Temporal owns reliability and state across time.

### ADR-003: AI writes candidates, not official facts

Decision: AI outputs can write parse results, semantic summaries, archive drafts, memory candidates, and traces. Official health records require confirmation or trusted-source rules.

Rationale: This preserves health data trust, traceability, and future B/G compliance.

### ADR-004: Structured facts outrank RAG

Decision: Drug allergies, chronic diseases, metrics, risk rules, reminders, and confirmed records are queried from structured tables first. RAG enriches explanation and historical context.

Rationale: Health management cannot depend on probabilistic retrieval for deterministic facts.

## 3. First Implementation Wave

### Task 1: Architecture document and package skeleton

**Files:**
- Create: `docs/plans/2026-05-09-health-intelligence-foundation.md`
- Create: `internal/healthai/orchestrator/types.go`
- Create: `internal/healthai/modelgateway/types.go`
- Create: `internal/healthai/registry/types.go`
- Create: `internal/healthai/contextengine/types.go`
- Create: `internal/healthai/rag/types.go`
- Create: `internal/healthai/memory/types.go`
- Create: `internal/healthai/governance/types.go`

**Acceptance:**
- Packages compile without importing Eino or Temporal directly.
- Public interfaces describe ownership boundaries.

### Task 2: Data foundation migration

**Files:**
- Create: `database/migrations/202605090002_create_health_ai_foundation.up.sql`
- Create: `database/migrations/202605090002_create_health_ai_foundation.down.sql`
- Modify: `internal/model/health_ai.go`

**Tables:**
- `ai_prompt_templates`
- `ai_schema_contracts`
- `ai_flow_definitions`
- `ai_flow_runs`
- `model_call_logs`
- `rag_corpora`
- `rag_documents`
- `rag_chunks`
- `health_memory_items`
- `health_memory_candidates`
- `ai_evaluation_samples`

**Acceptance:**
- Migration is idempotent.
- AI calls, flow runs, RAG chunks, memory items, and evaluation samples can be stored independently of C-side UI.

### Task 3: Orchestrator minimal implementation

**Files:**
- Create: `internal/healthai/orchestrator/orchestrator.go`
- Create: `internal/healthai/orchestrator/mock_flow_engine.go`
- Create: `internal/healthai/orchestrator/orchestrator_test.go`

**Behavior:**
- `RunFlow` loads a flow spec.
- Builds context via `ContextEngine`.
- Runs a `FlowEngine`.
- Validates output through governance hooks.
- Returns candidate writes but does not persist official facts.

### Task 4: Model Gateway minimal implementation

**Files:**
- Create: `internal/healthai/modelgateway/gateway.go`
- Create: `internal/healthai/modelgateway/mock.go`
- Create: `internal/healthai/modelgateway/gateway_test.go`

**Behavior:**
- Supports `GenerateText`, `AnalyzeImage`, `Embed`, and `Rerank`.
- Records request metadata through a logging interface.
- Real model service adapter is added behind this interface.

### Task 5: RAG and Memory substrate

**Files:**
- Create: `internal/healthai/rag/service.go`
- Create: `internal/healthai/memory/service.go`
- Create: focused tests for permission filtering and confirmed-only memory writes.

**Behavior:**
- RAG retrieval supports user/member/corpus filters.
- Memory promotion requires confirmed archive or trusted source.
- Unconfirmed memory stays in `health_memory_candidates`.

### Task 6: Temporal boundary

**Files:**
- Create: `internal/healthai/temporalworker/workflows.go`
- Create: `internal/healthai/temporalworker/activities.go`

**Behavior:**
- Define workflow and activity contracts first.
- The current API can call the orchestrator directly during early development.
- Switching report parsing to Temporal later should only replace invocation mode.

### Task 7: Integrate current C-side API into foundation

**Files:**
- Modify: `app/api/service/health_service.go`
- Modify: `app/api/handler/health_handler.go`

**Behavior:**
- Report/text parsing uses Health Intelligence Orchestrator.
- Current mock parser moves behind `ModelGateway` or `FlowEngine`.
- Archive draft confirmation remains the only official record write path.

## 4. Verification

Run:

```bash
go test ./...
go run ./cmd/artisan migrate up
```

Manual backend flow:

```text
login
-> create/read default family member
-> POST /api/v1/health-inputs
-> AI flow run + model call log + parse result + archive draft
-> confirm archive draft
-> official record + metric + timeline + risk alert
-> query trend/dashboard
```

## 5. Non-goals For This Wave

- No B-side UI.
- No autonomous open-ended medical agent.
- No model training pipeline.
- No frontend redesign.
- No replacement of existing Gin/GORM/service conventions.
