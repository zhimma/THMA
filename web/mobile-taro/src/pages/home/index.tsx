import React, { useEffect, useState } from 'react';
import { Button, Text, View } from '@tarojs/components';
import Taro, { useDidShow } from '@tarojs/taro';
import {
  EmptyState,
  GCard,
  GPage,
  GStatusTag,
  RecordRow,
  SkeletonState
} from '@/components';
import { fallbackMembers, fallbackSummary } from '@/data/fallback';
import { api } from '@/services/api';
import { getSession, requireLogin, setCurrentMember } from '@/store/session';
import type { DashboardSummary, FamilyMember, HealthRecord } from '@/types/domain';
import './index.scss';

export default function HomePage() {
  const [loading, setLoading] = useState(true);
  const [members, setMembers] = useState<FamilyMember[]>(fallbackMembers);
  const [current, setCurrent] = useState<FamilyMember | undefined>(getSession().currentMember);
  const [summary, setSummary] = useState<DashboardSummary>(fallbackSummary);

  useDidShow(() => {
    requireLogin();
    load();
  });

  useEffect(() => {
    load();
  }, []);

  async function load(member = current) {
    setLoading(true);
    try {
      const [memberList, dashboard] = await Promise.all([
        api.familyMembers(),
        api.dashboardSummary(member?.id)
      ]);
      setMembers(memberList.length ? memberList : fallbackMembers);
      const selected = member || memberList.find((item) => item.is_default) || memberList[0];
      setCurrent(selected);
      setCurrentMember(selected);
      setSummary(dashboard || fallbackSummary);
    } catch {
      const selected = member || current || fallbackMembers[0];
      setCurrent(selected);
      setCurrentMember(selected);
      setSummary(fallbackSummary);
    } finally {
      setLoading(false);
    }
  }

  function selectMember(member: FamilyMember) {
    setCurrent(member);
    setCurrentMember(member);
    load(member);
  }

  const records = summary.recent_records || [];
  const latestMetric = firstMetricRecord(records);
  const pendingCount = summary.pending_drafts || summary.confirmations?.length || 0;
  const riskCount = summary.open_risk_count || summary.alerts?.length || 0;
  const recordCount = summary.record_count || records.length || 0;
  const primaryDraft = summary.confirmations?.[0];

  return (
    <GPage>
      <View className='home__heroPanel'>
        <View className='home__heroTop'>
          <View>
            <Text className='home__eyebrow'>AI健康助手</Text>
            <Text className='home__title'>把报告变成可追踪的健康档案</Text>
          </View>
          <Button className='home__profileButton' onClick={() => Taro.switchTab({ url: '/pages/family/index' })}>
            我的
          </Button>
        </View>

        <Text className='home__subtitle'>
          上传报告、补充指标、确认归档，异常趋势会自动进入提醒。
        </Text>

        <View className='home__statusBar'>
          <View className='home__statusItem'>
            <Text className='home__statusValue'>{pendingCount}</Text>
            <Text className='home__statusLabel'>待确认</Text>
          </View>
          <View className='home__statusItem'>
            <Text className='home__statusValue'>{recordCount}</Text>
            <Text className='home__statusLabel'>健康档案</Text>
          </View>
          <View className='home__statusItem'>
            <Text className='home__statusValue'>{riskCount}</Text>
            <Text className='home__statusLabel'>异常提醒</Text>
          </View>
        </View>
      </View>

      <View className='home__memberBar'>
        <View className='home__memberText'>
          <Text className='home__memberName'>{current?.name || getSession().user?.nickname || '本人'}</Text>
          <Text className='home__memberMeta'>
            {current?.relationship || '本人'}{current?.age ? ` · ${current.age}岁` : ''}
          </Text>
        </View>
        <View className='home__memberList'>
          {members.slice(0, 3).map((member) => (
            <Button
              key={member.id}
              className={`home__memberChip ${current?.id === member.id ? 'home__memberChip--active' : ''}`}
              onClick={() => selectMember(member)}
            >
              {member.name}
            </Button>
          ))}
        </View>
      </View>

      <View className='home__primaryActions'>
        {[
          ['上传报告', '体检单、化验单、病历', '/pages/assistant/index?mode=upload'],
          ['记录指标', '血压、血糖、体重', '/pages/assistant/index?mode=note']
        ].map(([label, desc, url]) => (
          <Button key={label} className='home__primaryAction' onClick={() => openTarget(url)}>
            <Text className='home__primaryIcon'>{label === '上传报告' ? '＋' : '✎'}</Text>
            <Text className='home__primaryText'>{label}</Text>
            <Text className='home__primaryDesc'>{desc}</Text>
          </Button>
        ))}
      </View>

      <View className='home__secondaryActions'>
        {[
          ['待归档', '/pages/archive/index'],
          ['健康档案', '/pages/records/list/index'],
          ['问趋势', '/pages/trends/index'],
          ['问AI', '/pages/assistant/index']
        ].map(([label, url]) => (
          <Button key={label} className='home__secondaryAction' onClick={() => openTarget(url)}>
            {label}
          </Button>
        ))}
      </View>

      {loading ? (
        <SkeletonState rows={4} />
      ) : (
        <>
          <GCard>
            <View className='home__focusHead'>
              <View>
                <Text className='home__sectionTitle'>今日重点</Text>
                <Text className='home__sectionMeta'>
                  {pendingCount ? '先确认AI提取结果，再进入正式档案' : '当前没有待处理内容'}
                </Text>
              </View>
              <GStatusTag kind={pendingCount ? 'pending' : 'ok'}>{pendingCount ? '待处理' : '正常'}</GStatusTag>
            </View>

            <View className='home__focusCard'>
              <View className='home__focusMain'>
                <Text className='home__focusTitle'>{primaryDraft?.title || '暂无待确认归档'}</Text>
                <Text className='home__focusBody'>
                  {primaryDraft?.summary || '上传体检报告或手动记录指标后，AI 解析结果会在这里等待你确认。'}
                </Text>
              </View>
              <Button className='home__focusButton' onClick={() => Taro.navigateTo({ url: '/pages/archive/index' })}>
                去确认
              </Button>
            </View>
          </GCard>

          <GCard>
            <View className='home__sectionHead'>
              <View>
                <Text className='home__sectionTitle'>最近指标</Text>
                <Text className='home__sectionMeta'>用于观察变化趋势，不替代医生诊断</Text>
              </View>
              <Button className='home__plainLink' onClick={() => Taro.switchTab({ url: '/pages/trends/index' })}>
                看趋势
              </Button>
            </View>
            <View className='home__metricPanel'>
              <View>
                <Text className='home__metricName'>{latestMetric.title}</Text>
                <View className='home__metricValueLine'>
                  <Text className='home__metricValue'>{latestMetric.value}</Text>
                  {latestMetric.unit ? <Text className='home__metricUnit'>{latestMetric.unit}</Text> : null}
                </View>
              </View>
              <GStatusTag kind={latestMetric.status || 'info'}>{readableStatus(latestMetric.status)}</GStatusTag>
            </View>
          </GCard>

          <GCard
            title='近期档案'
            actionText='全部档案'
            onAction={() => Taro.switchTab({ url: '/pages/records/list/index' })}
          >
            <View className='home__recordList'>
              {records.slice(0, 3).length ? (
                records.slice(0, 3).map((record) => (
                  <RecordRow
                    key={record.id}
                    record={record}
                    onClick={() => Taro.navigateTo({ url: `/pages/records/detail/index?id=${record.id}` })}
                  />
                ))
              ) : (
                <EmptyState title='还没有健康档案' body='先用 AI 助手提交一条健康输入。' />
              )}
            </View>
          </GCard>
        </>
      )}
    </GPage>
  );
}

function openTarget(url: string) {
  if (url.includes('/assistant') || url.includes('/records/list') || url.includes('/trends') || url.includes('/family')) {
    Taro.switchTab({ url: url.split('?')[0] });
    return;
  }
  Taro.navigateTo({ url });
}

function firstMetricRecord(records: HealthRecord[]) {
  for (const record of records) {
    const metric = record.data?.metrics?.[0];
    if (metric) {
      return {
        title: metric.name || record.title,
        value: `${metric.value || '--'}`,
        unit: metric.unit || '',
        status: record.status
      };
    }
    if (record.value) {
      return {
        title: record.title,
        value: `${record.value}`,
        unit: record.unit || '',
        status: record.status
      };
    }
  }
  return { title: '尿酸', value: '--', unit: 'umol/L', status: 'info' };
}

function readableStatus(status?: string) {
  const value = `${status || ''}`.toLowerCase();
  if (value.includes('high')) return '偏高';
  if (value.includes('low')) return '偏低';
  if (value.includes('watch') || value.includes('warning')) return '关注';
  if (value.includes('stable') || value.includes('normal') || value.includes('ok')) return '稳定';
  return '参考';
}
