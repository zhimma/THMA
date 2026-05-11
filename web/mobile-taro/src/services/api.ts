import Taro from '@tarojs/taro';
import { clearSession, getSession, setTokens } from '@/store/session';
import type {
  AgentChatResult,
  AgentMessage,
  AgentSession,
  ArchiveDraft,
  DashboardSummary,
  FamilyMember,
  HealthRecord,
  Material,
  MetricTrendPoint,
  RiskAlert,
  TimelineItem,
  User
} from '@/types/domain';

const API_BASE = '/api/v1';

interface ApiEnvelope<T> {
  data?: T;
  code?: number;
  message?: string;
}

interface ListPayload<T> {
  list?: T[];
}

interface PointsPayload<T> {
  points?: T[];
}

interface TokenPayload {
  token?: string;
  access_token?: string;
  refresh_token: string;
  user?: User;
  user_id?: string;
  phone?: string;
  nickname?: string;
}

type RequestOptions = Omit<Taro.request.Option, 'url' | 'success' | 'fail'>;

async function request<T>(path: string, options: RequestOptions = {}, retry = true): Promise<T> {
  const session = getSession();
  const header = {
    'Content-Type': 'application/json',
    ...(session.token ? { Authorization: `Bearer ${session.token}` } : {}),
    ...options.header
  };

  const response = await Taro.request<ApiEnvelope<T> | T>({
    ...options,
    url: `${API_BASE}${path}`,
    header
  });

  if (response.statusCode === 401 && retry && session.refreshToken) {
    const refreshed = await refreshAuth(session.refreshToken);
    if (refreshed) return request<T>(path, options, false);
  }

  if (response.statusCode < 200 || response.statusCode >= 300) {
    throw new Error(readMessage(response.data) || `Request failed: ${response.statusCode}`);
  }

  const body = response.data;
  if (isEnvelope<T>(body)) return body.data as T;
  return body as T;
}

function isEnvelope<T>(body: ApiEnvelope<T> | T): body is ApiEnvelope<T> {
  return Boolean(body && typeof body === 'object' && ('data' in body || 'message' in body));
}

function readMessage(body: unknown) {
  if (body && typeof body === 'object' && 'message' in body) {
    const message = (body as { message?: unknown }).message;
    return typeof message === 'string' ? message : '';
  }
  return '';
}

async function refreshAuth(refreshToken: string) {
  try {
    const result = await request<TokenPayload>(
      '/auth/refresh',
      {
        method: 'POST',
        data: { refresh_token: refreshToken }
      },
      false
    );
    setTokens(result.token || result.access_token || '', result.refresh_token);
    return true;
  } catch {
    clearSession();
    Taro.redirectTo({ url: '/pages/login/index' });
    return false;
  }
}

function asList<T>(payload: T[] | ListPayload<T>) {
  return Array.isArray(payload) ? payload : payload.list || [];
}

function asPoints<T>(payload: T[] | PointsPayload<T>) {
  return Array.isArray(payload) ? payload : payload.points || [];
}

function normalizeTrendPoints(points: MetricTrendPoint[]) {
  return points.map((point) => ({
    ...point,
    date: point.date || point.measured_at || ''
  }));
}

function normalizeTimelineItems(items: TimelineItem[]) {
  return items.map((item) => ({
    ...item,
    date: item.date || item.occurred_at || '',
    description: item.description || item.summary
  }));
}

function normalizeUser(payload: TokenPayload): User {
  return payload.user || {
    id: payload.user_id || '',
    user_id: payload.user_id,
    phone: payload.phone,
    nickname: payload.nickname || payload.phone
  };
}

function normalizeToken(payload: TokenPayload) {
  return {
    token: payload.token || payload.access_token || '',
    refresh_token: payload.refresh_token,
    user: normalizeUser(payload)
  };
}

export const api = {
  sendSmsCode(phone: string) {
    return request<{ ok: boolean }>('/auth/sms-code', {
      method: 'POST',
      data: { phone }
    });
  },
  async login(phone: string, code: string) {
    const result = await request<TokenPayload>('/auth/login', {
      method: 'POST',
      data: { phone, code }
    });
    return normalizeToken(result);
  },
  me() {
    return request<User>('/me');
  },
  async familyMembers() {
    return asList(await request<FamilyMember[] | ListPayload<FamilyMember>>('/family-members'));
  },
  createFamilyMember(data: Record<string, unknown>) {
    return request<FamilyMember>('/family-members', {
      method: 'POST',
      data
    });
  },
  updateFamilyMember(id: string, data: Record<string, unknown>) {
    return request<FamilyMember>(`/family-members/${id}`, {
      method: 'PUT',
      data
    });
  },
  deleteFamilyMember(id: string) {
    return request(`/family-members/${id}`, { method: 'DELETE' });
  },
  dashboardSummary(memberId?: string) {
    return request<DashboardSummary>('/dashboard/summary', {
      data: memberId ? { family_member_id: memberId } : undefined
    });
  },
  healthInputs(data: Record<string, unknown>) {
    return request<Material>('/health-inputs', {
      method: 'POST',
      data
    });
  },
  async materials() {
    return asList(await request<Material[] | ListPayload<Material>>('/materials'));
  },
  material(id: string) {
    return request<Material>(`/materials/${id}`);
  },
  parseStatus(id: string) {
    return request<Material>(`/materials/${id}/parse-status`);
  },
  reparse(id: string) {
    return request(`/materials/${id}/reparse`, { method: 'POST' });
  },
  async archiveDrafts() {
    return asList(await request<ArchiveDraft[] | ListPayload<ArchiveDraft>>('/archive-drafts'));
  },
  confirmDraft(id: string) {
    return request(`/archive-drafts/${id}/confirm`, { method: 'POST' });
  },
  editConfirmDraft(id: string, data: Record<string, unknown>) {
    return request(`/archive-drafts/${id}/edit-confirm`, { method: 'POST', data });
  },
  ignoreDraft(id: string) {
    return request(`/archive-drafts/${id}/ignore`, { method: 'POST' });
  },
  async healthRecords() {
    return asList(await request<HealthRecord[] | ListPayload<HealthRecord>>('/health-records'));
  },
  healthRecord(id: string) {
    return request<HealthRecord>(`/health-records/${id}`);
  },
  async timeline() {
    const items = asList(await request<TimelineItem[] | ListPayload<TimelineItem>>('/health-timeline'));
    return normalizeTimelineItems(items);
  },
  async metricTrend(metricCode: string) {
    const points = asPoints(await request<MetricTrendPoint[] | PointsPayload<MetricTrendPoint>>(`/metrics/${metricCode}/trend`));
    return normalizeTrendPoints(points);
  },
  async riskAlerts() {
    return asList(await request<RiskAlert[] | ListPayload<RiskAlert>>('/risk-alerts'));
  },
  handleRisk(id: string, status = 'handled') {
    return request<RiskAlert>(`/risk-alerts/${id}/handle`, {
      method: 'POST',
      data: { status }
    });
  },
  agentChat(data: { session_id?: string; family_member_id?: string; message: string }) {
    return request<AgentChatResult>('/agent/chat', {
      method: 'POST',
      data
    });
  },
  async agentSessions() {
    return asList(await request<AgentSession[] | ListPayload<AgentSession>>('/agent/sessions'));
  },
  async agentMessages(sessionId: string) {
    return asList(await request<AgentMessage[] | ListPayload<AgentMessage>>(`/agent/sessions/${sessionId}/messages`));
  },
  agentRun<T = Record<string, unknown>>(runId: string) {
    return request<T>(`/agent/runs/${runId}`);
  }
};
