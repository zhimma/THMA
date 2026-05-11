export type ID = string;

export interface User {
  user_id?: ID;
  id: ID;
  name?: string;
  nickname?: string;
  phone?: string;
  avatar_url?: string;
}

export interface FamilyMember {
  id: ID;
  name: string;
  relationship?: string;
  sex?: string;
  age?: number;
  is_default?: boolean;
}

export type StatusKind =
  | 'ok'
  | 'info'
  | 'pending'
  | 'warning'
  | 'danger'
  | 'muted';

export interface Material {
  id: ID;
  title?: string;
  filename?: string;
  source_type?: string;
  parse_status?: string;
  flow_status?: string;
  flow_trace_id?: string;
  parse_error?: string;
  created_at?: string;
  evidence_url?: string;
}

export interface ArchiveDraft {
  id: ID;
  title: string;
  category?: string;
  summary?: string;
  source_name?: string;
  status?: string;
  confidence?: number;
  created_at?: string;
  occurred_at?: string;
  evidence_url?: string;
  draft_data?: {
    metrics?: Array<{
      code?: string;
      name?: string;
      value?: number | string;
      unit?: string;
      reference_low?: number;
      reference_high?: number;
    }>;
    concerns?: Array<{
      title?: string;
      severity?: string;
      description?: string;
    }>;
  };
}

export interface HealthRecord {
  id: ID;
  title: string;
  category?: string;
  occurred_at?: string;
  source_name?: string;
  summary?: string;
  value?: string;
  unit?: string;
  status?: string;
  evidence_url?: string;
  data?: {
    metrics?: Array<{
      code?: string;
      name?: string;
      value?: number | string;
      unit?: string;
      reference_low?: number;
      reference_high?: number;
    }>;
  };
}

export interface TimelineItem {
  id: ID;
  occurred_at?: string;
  summary?: string;
  date: string;
  title: string;
  description?: string;
  source_name?: string;
  status?: string;
}

export interface MetricTrendPoint {
  measured_at?: string;
  metric_code?: string;
  metric_name?: string;
  date: string;
  value: number;
  unit?: string;
}

export interface RiskAlert {
  id: ID;
  title: string;
  level?: 'info' | 'warning' | 'danger';
  severity?: string;
  status?: string;
  description?: string;
  evidence_url?: string;
}

export interface DashboardSummary {
  record_count?: number;
  open_risk_count?: number;
  pending_drafts?: number;
  noticed?: Array<{
    id: ID;
    title: string;
    description?: string;
    source_name?: string;
    evidence_url?: string;
    level?: StatusKind;
  }>;
  confirmations?: ArchiveDraft[];
  recent_records?: HealthRecord[];
  alerts?: RiskAlert[];
}

export interface AgentEvidence {
  type: string;
  id?: ID;
  title?: string;
  data?: Record<string, unknown>;
}

export interface AgentSuggestedAction {
  type: string;
  label: string;
  payload?: Record<string, unknown>;
}

export interface AgentChatResult {
  session_id: ID;
  run_id: ID;
  intent: string;
  answer: string;
  suggested_actions?: AgentSuggestedAction[];
  evidence?: AgentEvidence[];
}

export interface AgentMessage {
  id: ID;
  session_id: ID;
  role: 'user' | 'assistant' | string;
  content: string;
  content_type?: string;
  metadata?: {
    run_id?: ID;
    intent?: string;
    suggested_actions?: AgentSuggestedAction[];
    evidence?: AgentEvidence[];
  };
  created_at?: string;
}

export interface AgentSession {
  id: ID;
  title: string;
  status?: string;
  family_member_id?: ID;
  created_at?: string;
  updated_at?: string;
}
