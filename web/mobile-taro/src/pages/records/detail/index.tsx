import React, { useEffect, useState } from 'react';
import { Text, View } from '@tarojs/components';
import { EvidenceLink, GButton, GCard, GPage, GStatusTag, SkeletonState } from '@/components';
import { fallbackRecords } from '@/data/fallback';
import { api } from '@/services/api';
import type { HealthRecord } from '@/types/domain';
import { formatDate, getRouteParam, showToast } from '@/utils/platform';
import './index.scss';

export default function RecordDetailPage() {
  const [record, setRecord] = useState<HealthRecord | undefined>();
  const [loading, setLoading] = useState(true);
  const id = getRouteParam('id');

  useEffect(() => {
    load();
  }, [id]);

  async function load() {
    setLoading(true);
    try {
      setRecord(await api.healthRecord(id));
    } catch {
      setRecord(fallbackRecords.find((item) => item.id === id) || fallbackRecords[0]);
    } finally {
      setLoading(false);
    }
  }

  if (loading) {
    return (
      <GPage title='档案详情'>
        <SkeletonState rows={3} />
      </GPage>
    );
  }

  if (!record) {
    return (
      <GPage title='档案详情'>
        <GCard>未找到这条档案。</GCard>
      </GPage>
    );
  }

  return (
    <GPage title={record.title} subtitle={`${record.category || '健康记录'} · ${formatDate(record.occurred_at)}`}>
      <GCard tone='soft'>
        <View className='detail__valueRow'>
          <Text className='detail__value'>{[record.value, record.unit].filter(Boolean).join(' ') || '暂无数值'}</Text>
          {record.status ? <GStatusTag kind={record.status}>{record.status}</GStatusTag> : null}
        </View>
        {record.summary ? <Text className='detail__summary'>{record.summary}</Text> : null}
      </GCard>

      <GCard title='来源'>
        <Text className='detail__fieldLabel'>资料名称</Text>
        <Text className='detail__fieldValue'>{record.source_name || '未提供'}</Text>
        <Text className='detail__fieldLabel'>记录日期</Text>
        <Text className='detail__fieldValue'>{formatDate(record.occurred_at)}</Text>
        <EvidenceLink url={record.evidence_url} />
      </GCard>

      <GCard title='操作'>
        <GButton variant='secondary' onClick={() => showToast('后续接入档案更正流程')}>
          申请更正
        </GButton>
      </GCard>
    </GPage>
  );
}
