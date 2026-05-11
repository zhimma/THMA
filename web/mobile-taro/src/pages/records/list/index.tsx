import React, { useEffect, useState } from 'react';
import { Picker, View } from '@tarojs/components';
import Taro, { useDidShow } from '@tarojs/taro';
import { EmptyState, GCard, GPage, GSegmentedControl, RecordRow, SkeletonState } from '@/components';
import { fallbackRecords } from '@/data/fallback';
import { api } from '@/services/api';
import { requireLogin } from '@/store/session';
import type { HealthRecord } from '@/types/domain';
import './index.scss';

type Filter = 'all' | 'labs' | 'vitals';

export default function RecordsPage() {
  const [records, setRecords] = useState<HealthRecord[]>(fallbackRecords);
  const [filter, setFilter] = useState<Filter>('all');
  const [loading, setLoading] = useState(true);
  const categories = [
    '全部分类',
    ...Array.from(
      new Set(records.map((item) => item.category).filter((item): item is string => Boolean(item)))
    )
  ];
  const [categoryIndex, setCategoryIndex] = useState(0);

  useDidShow(() => {
    requireLogin();
  });

  useEffect(() => {
    load();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const result = await api.healthRecords();
      setRecords(result.length ? result : []);
    } catch {
      setRecords(fallbackRecords);
    } finally {
      setLoading(false);
    }
  }

  const selectedCategory = categories[categoryIndex];
  const visible = records.filter((record) => {
    if (selectedCategory && selectedCategory !== '全部分类' && record.category !== selectedCategory) return false;
    if (filter === 'labs') return /blood|lab|lipid|metabolic|尿酸|甘油|检验/i.test(record.category || record.title);
    if (filter === 'vitals') return /vital|pressure|weight|heart|血压|体重|心率/i.test(record.category || record.title);
    return true;
  });

  return (
    <GPage title='健康档案' subtitle='已确认归档的健康记录，保留日期、状态和来源。'>
      <GSegmentedControl
        value={filter}
        options={[
          { label: '全部', value: 'all' },
          { label: '检验', value: 'labs' },
          { label: '体征', value: 'vitals' }
        ]}
        onChange={setFilter}
      />
      <Picker
        mode='selector'
        range={categories}
        value={categoryIndex}
        onChange={(event) => setCategoryIndex(Number(event.detail.value))}
      >
        <View className='records__picker'>{selectedCategory || '全部分类'}</View>
      </Picker>

      <GCard>
        {loading ? (
          <SkeletonState rows={4} />
        ) : visible.length ? (
          visible.map((record) => (
            <RecordRow
              key={record.id}
              record={record}
              onClick={() => Taro.navigateTo({ url: `/pages/records/detail/index?id=${record.id}` })}
            />
          ))
        ) : (
          <EmptyState title='暂无档案' body='上传资料并确认 AI 草稿后，健康档案会显示在这里。' />
        )}
      </GCard>
    </GPage>
  );
}
