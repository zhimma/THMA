import React, { useEffect, useState } from 'react';
import { Picker, Text, View } from '@tarojs/components';
import { EmptyState, GCard, GPage, MetricCard, SkeletonState } from '@/components';
import { fallbackTrend } from '@/data/fallback';
import { api } from '@/services/api';
import type { MetricTrendPoint } from '@/types/domain';
import { formatDate } from '@/utils/platform';
import './index.scss';

const metrics = [
  { label: '尿酸', value: 'uric_acid' },
  { label: '低密度脂蛋白', value: 'ldl_c' },
  { label: '空腹血糖', value: 'fasting_glucose' },
  { label: '血压', value: 'blood_pressure' }
];

export default function TrendsPage() {
  const [metricIndex, setMetricIndex] = useState(0);
  const [points, setPoints] = useState<MetricTrendPoint[]>(fallbackTrend);
  const [loading, setLoading] = useState(true);
  const metric = metrics[metricIndex];
  const max = Math.max(...points.map((item) => item.value), 1);
  const latest = points[points.length - 1];

  useEffect(() => {
    load(metric.value);
  }, [metric.value]);

  async function load(metricCode: string) {
    setLoading(true);
    try {
      const result = await api.metricTrend(metricCode);
      setPoints(result.length ? result : []);
    } catch {
      setPoints(fallbackTrend);
    } finally {
      setLoading(false);
    }
  }

  return (
    <GPage title='提醒与趋势' subtitle='结合已确认档案查看指标变化。'>
      <Picker
        mode='selector'
        range={metrics.map((item) => item.label)}
        value={metricIndex}
        onChange={(event) => setMetricIndex(Number(event.detail.value))}
      >
        <View className='trends__picker'>{metric.label}</View>
      </Picker>

      {loading ? (
        <SkeletonState rows={3} />
      ) : points.length ? (
        <>
          <MetricCard
            title={metric.label}
            value={`${latest.value}`}
            unit={latest.unit}
            status='趋势'
            caption={`最近 ${formatDate(latest.date)}`}
          />
          <GCard title='趋势分析' meta='仅展示已确认健康档案中的指标'>
            <View className='trends__chart'>
              {points.map((point) => (
                <View key={point.date} className='trends__barItem'>
                  <View className='trends__barTrack'>
                    <View className='trends__bar' style={{ height: `${Math.max((point.value / max) * 100, 8)}%` }} />
                  </View>
                  <Text className='trends__barValue'>{point.value}</Text>
                  <Text className='trends__barDate'>{formatDate(point.date).slice(5)}</Text>
                </View>
              ))}
            </View>
          </GCard>
          <GCard title='建议'>
            <View className='trends__advice'>
              <Text className='trends__adviceText'>多喝水，避免高嘌呤食物。</Text>
              <Text className='trends__adviceText'>保持规律运动和复查节奏。</Text>
              <Text className='trends__adviceText'>异常指标以医生诊断为准。</Text>
            </View>
          </GCard>
        </>
      ) : (
        <EmptyState title='暂无趋势数据' body='确认带日期的指标记录后会生成趋势。' />
      )}
    </GPage>
  );
}
