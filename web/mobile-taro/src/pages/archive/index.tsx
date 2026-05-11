import React, { useEffect, useState } from 'react';
import { Text, View } from '@tarojs/components';
import { useDidShow } from '@tarojs/taro';
import { DraftCard, EmptyState, GCard, GPage, GStatusTag, SkeletonState } from '@/components';
import { fallbackDrafts } from '@/data/fallback';
import { api } from '@/services/api';
import { requireLogin } from '@/store/session';
import type { ArchiveDraft } from '@/types/domain';
import { showToast } from '@/utils/platform';
import './index.scss';

export default function ArchivePage() {
  const [drafts, setDrafts] = useState<ArchiveDraft[]>(fallbackDrafts);
  const [loading, setLoading] = useState(true);

  useDidShow(() => {
    requireLogin();
    load();
  });

  useEffect(() => {
    load();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const result = await api.archiveDrafts();
      setDrafts(result.length ? result : []);
    } catch {
      setDrafts(fallbackDrafts);
    } finally {
      setLoading(false);
    }
  }

  async function handleAction(id: string, action: 'confirm' | 'edit' | 'ignore') {
    try {
      if (action === 'confirm') await api.confirmDraft(id);
      if (action === 'edit') await api.editConfirmDraft(id, {});
      if (action === 'ignore') await api.ignoreDraft(id);
      setDrafts((items) => items.filter((item) => item.id !== id));
      showToast(action === 'ignore' ? 'Ignored' : 'Saved', 'success');
    } catch (error) {
      showToast(error instanceof Error ? error.message : 'Action failed');
    }
  }

  return (
    <GPage title='待确认归档' subtitle='AI 生成结构化数据卡片，确认后才进入正式健康档案。'>
      {loading ? (
        <SkeletonState rows={3} />
      ) : drafts.length ? (
        <View className='archive__list'>
          <GCard title={`待确认 ${drafts.length} 项`} meta='请核对来源资料'>
            <View className='archive__summary'>
              <Text className='archive__summaryValue'>{drafts.length}</Text>
              <Text className='archive__summaryText'>项 AI 提取结果等待确认</Text>
            </View>
          </GCard>
          {drafts.map((draft) => (
            <View key={draft.id} className='archive__draftWrap'>
              <DraftCard
                draft={draft}
                onConfirm={() => handleAction(draft.id, 'confirm')}
                onEditConfirm={() => handleAction(draft.id, 'edit')}
                onIgnore={() => handleAction(draft.id, 'ignore')}
              />
              {draft.draft_data?.metrics?.length ? (
                <View className='archive__metrics'>
                  {draft.draft_data.metrics.slice(0, 3).map((metric) => (
                    <View key={metric.code || metric.name} className='archive__metric'>
                      <Text className='archive__metricName'>{metric.name || metric.code}</Text>
                      <Text className='archive__metricValue'>
                        {metric.value} {metric.unit}
                      </Text>
                      <GStatusTag kind='pending'>待确认</GStatusTag>
                    </View>
                  ))}
                </View>
              ) : null}
            </View>
          ))}
        </View>
      ) : (
        <EmptyState title='暂无待确认归档' body='从 AI 助手提交健康输入后，结构化结果会出现在这里。' />
      )}
    </GPage>
  );
}
