import React, { useEffect, useState } from 'react';
import { Text, View } from '@tarojs/components';
import { EmptyState, GCard, GPage, GStatusTag, SkeletonState } from '@/components';
import { fallbackTimeline } from '@/data/fallback';
import { api } from '@/services/api';
import type { TimelineItem } from '@/types/domain';
import { formatDate } from '@/utils/platform';
import './index.scss';

export default function TimelinePage() {
  const [items, setItems] = useState<TimelineItem[]>(fallbackTimeline);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    load();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const result = await api.timeline();
      setItems(result.length ? result : []);
    } catch {
      setItems(fallbackTimeline);
    } finally {
      setLoading(false);
    }
  }

  return (
    <GPage title='健康时间线' subtitle='按日期查看上传资料、AI 草稿和已确认档案。'>
      <GCard>
        {loading ? (
          <SkeletonState rows={4} />
        ) : items.length ? (
          <View className='timeline__list'>
            {items.map((item) => (
              <View key={item.id} className='timeline__item'>
                <View className='timeline__dot' />
                <View className='timeline__body'>
                  <View className='timeline__top'>
                    <Text className='timeline__date'>{formatDate(item.date)}</Text>
                    <GStatusTag kind={item.status}>{item.status || '记录'}</GStatusTag>
                  </View>
                  <Text className='timeline__title'>{item.title}</Text>
                  {item.description ? <Text className='timeline__desc'>{item.description}</Text> : null}
                  {item.source_name ? <Text className='timeline__source'>来源：{item.source_name}</Text> : null}
                </View>
              </View>
            ))}
          </View>
        ) : (
          <EmptyState title='暂无时间线' body='上传资料、确认归档后会自动沉淀到这里。' />
        )}
      </GCard>
    </GPage>
  );
}
