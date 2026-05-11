import type {
  ArchiveDraft,
  DashboardSummary,
  FamilyMember,
  HealthRecord,
  MetricTrendPoint,
  RiskAlert,
  TimelineItem
} from '@/types/domain';

export const fallbackMembers: FamilyMember[] = [
  { id: 'self', name: '李小雨', relationship: '本人', age: 28, is_default: true },
  { id: 'mom', name: '妈妈', relationship: '家人', age: 58 }
];

export const fallbackDrafts: ArchiveDraft[] = [
  {
    id: 'draft-1',
    title: '尿酸报告待确认',
    summary: 'AI 提取到尿酸 465 umol/L，请确认后归档。',
    source_name: '体检报告图片',
    status: 'pending',
    confidence: 0.86,
    created_at: '2026-05-08'
  },
  {
    id: 'draft-2',
    title: '用药记录缺少日期',
    summary: 'AI 识别到用药信息，但开始日期不明确。',
    source_name: '门诊记录',
    status: 'needs_review',
    confidence: 0.68,
    created_at: '2026-05-06'
  }
];

export const fallbackRecords: HealthRecord[] = [
  {
    id: 'record-1',
    title: '尿酸',
    category: 'lab_report',
    value: '465',
    unit: 'umol/L',
    status: 'High',
    occurred_at: '2026-05-08',
    source_name: '5月体检报告',
    summary: '高于参考范围，建议复查。'
  },
  {
    id: 'record-2',
    title: '甘油三酯',
    category: 'lab_report',
    value: '2.35',
    unit: 'mmol/L',
    status: 'Watch',
    occurred_at: '2026-05-08',
    source_name: '5月体检报告',
    summary: '高于参考范围，建议结合饮食运动管理。'
  },
  {
    id: 'record-3',
    title: '血压',
    category: 'vitals',
    value: '124/78',
    unit: 'mmHg',
    status: 'Stable',
    occurred_at: '2026-05-03',
    source_name: '手动记录'
  }
];

export const fallbackTimeline: TimelineItem[] = [
  {
    id: 'tl-1',
    date: '2026-05-08',
    title: '体检报告已解析',
    description: '提取 3 个指标，等待确认归档。',
    source_name: '体检报告',
    status: 'pending'
  },
  {
    id: 'tl-2',
    date: '2026-05-03',
    title: '血压已记录',
    description: '家庭血压记录已保存。',
    source_name: '手动输入',
    status: 'ok'
  }
];

export const fallbackTrend: MetricTrendPoint[] = [
  { date: '2026-02-18', value: 502, unit: 'umol/L' },
  { date: '2026-04-10', value: 465, unit: 'umol/L' },
  { date: '2026-05-20', value: 430, unit: 'umol/L' }
];

export const fallbackAlerts: RiskAlert[] = [
  {
    id: 'alert-1',
    title: '尿酸偏高',
    level: 'warning',
    description: '建议结合医生建议复查，并记录饮食运动变化。'
  }
];

export const fallbackSummary: DashboardSummary = {
  noticed: [
    {
      id: 'notice-1',
      title: '新体检指标待确认',
      description: 'AI 已从体检报告中提取尿酸、甘油三酯等指标。',
      source_name: '5月体检报告',
      level: 'info'
    },
    {
      id: 'notice-2',
      title: '1 条用药记录需要补充日期',
      description: '确认日期后再写入长期健康档案。',
      source_name: '门诊记录',
      level: 'pending'
    }
  ],
  confirmations: fallbackDrafts,
  recent_records: fallbackRecords,
  alerts: fallbackAlerts
};
