import React, { useEffect, useState } from 'react';
import { Button, Input, Switch, Text, View } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { EmptyState, GButton, GCard, GMemberChip, GPage, MetricCard, SkeletonState } from '@/components';
import { fallbackMembers, fallbackSummary } from '@/data/fallback';
import { api } from '@/services/api';
import { clearSession, getSession, setCurrentMember } from '@/store/session';
import type { DashboardSummary, FamilyMember } from '@/types/domain';
import { showToast } from '@/utils/platform';
import './index.scss';

export default function FamilyPage() {
  const [members, setMembers] = useState<FamilyMember[]>(fallbackMembers);
  const [current, setCurrent] = useState<FamilyMember | undefined>(getSession().currentMember);
  const [summary, setSummary] = useState<DashboardSummary>(fallbackSummary);
  const [showShared, setShowShared] = useState(true);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [name, setName] = useState('');
  const [relationship, setRelationship] = useState('');
  const user = getSession().user;

  useEffect(() => {
    load();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const [result, dashboard] = await Promise.all([api.familyMembers(), api.dashboardSummary()]);
      setMembers(result.length ? result : []);
      setSummary(dashboard || fallbackSummary);
      setCurrent(getSession().currentMember || result.find((item) => item.is_default) || result[0]);
    } catch {
      setMembers(fallbackMembers);
      setSummary(fallbackSummary);
      setCurrent(getSession().currentMember || fallbackMembers[0]);
    } finally {
      setLoading(false);
    }
  }

  function select(member: FamilyMember) {
    setCurrent(member);
    setCurrentMember(member);
    showToast(`当前成员：${member.name}`, 'success');
  }

  async function createMember() {
    if (!name.trim()) return showToast('请输入成员姓名');
    setSaving(true);
    try {
      const member = await api.createFamilyMember({
        name: name.trim(),
        relationship: relationship.trim() || 'family'
      });
      setName('');
      setRelationship('');
      setMembers((items) => [...items, member]);
      select(member);
      showToast('成员已添加', 'success');
    } catch (error) {
      showToast(error instanceof Error ? error.message : '创建失败');
    } finally {
      setSaving(false);
    }
  }

  function logout() {
    clearSession();
    Taro.redirectTo({ url: '/pages/login/index' });
  }

  return (
    <GPage title='我的' subtitle='个人健康管理中心'>
      {loading ? (
        <SkeletonState rows={4} />
      ) : (
        <>
          <View className='mine__profile'>
            <View className='mine__avatar'>{(user?.nickname || current?.name || '我').slice(0, 1)}</View>
            <View className='mine__profileText'>
              <Text className='mine__name'>{user?.nickname || current?.name || '李小雨'}</Text>
              <Text className='mine__meta'>{user?.phone || '已认证'} · 当前管理 {current?.name || '本人'}</Text>
            </View>
          </View>

          <GCard title='我的健康概览' meta='更新时间：刚刚'>
            <View className='mine__overviewGrid'>
              <MetricCard title='健康档案' value={`${summary.record_count || summary.recent_records?.length || 0}`} unit='条' status='info' />
              <MetricCard title='异常指标' value={`${summary.open_risk_count || summary.alerts?.length || 0}`} unit='项' status='warning' />
              <MetricCard title='待确认' value={`${summary.pending_drafts || summary.confirmations?.length || 0}`} unit='项' status='pending' />
              <MetricCard title='家庭成员' value={`${members.length}`} unit='人' status='ok' />
            </View>
          </GCard>

          <GCard title='常用功能'>
            <View className='mine__functionGrid'>
              {[
                ['健康档案馆', '/pages/records/list/index'],
                ['体检报告', '/pages/archive/index'],
                ['健康趋势', '/pages/trends/index'],
                ['用药记录', '/pages/records/list/index'],
                ['随访记录', '/pages/timeline/index'],
                ['提醒中心', '/pages/trends/index']
              ].map(([label, url]) => (
                <Button key={label} className='mine__function' onClick={() => openTarget(url)}>
                  <Text className='mine__functionIcon'>◇</Text>
                  <Text className='mine__functionText'>{label}</Text>
                </Button>
              ))}
            </View>
          </GCard>

          {members.length ? (
            <GCard title='家庭成员管理'>
              <View className='mine__chips'>
                {members.map((member) => (
                  <GMemberChip
                    key={member.id}
                    member={member}
                    active={current?.id === member.id}
                    onClick={() => select(member)}
                  />
                ))}
              </View>
            </GCard>
          ) : (
            <EmptyState title='暂无家庭成员' body='可以先添加本人或家人，用于测试多成员档案。' />
          )}

          <GCard title='添加成员'>
            <Input
              className='mine__input'
              value={name}
              placeholder='姓名'
              onInput={(event) => setName(event.detail.value)}
            />
            <Input
              className='mine__input'
              value={relationship}
              placeholder='关系'
              onInput={(event) => setRelationship(event.detail.value)}
            />
            <GButton variant='secondary' disabled={saving} onClick={createMember}>
              添加成员
            </GButton>
          </GCard>

          <GCard title='设置与隐私'>
            <View className='mine__setting'>
              <View className='mine__settingText'>
                <Text className='mine__settingTitle'>显示共享家庭档案</Text>
                <Text className='mine__settingBody'>用于本地测试的前端偏好。</Text>
              </View>
              <Switch checked={showShared} color='#165DFF' onChange={(event) => setShowShared(event.detail.value)} />
            </View>
            <Button className='mine__row' onClick={logout}>退出登录</Button>
          </GCard>
        </>
      )}
    </GPage>
  );
}

function openTarget(url: string) {
  if (url.includes('/records/list') || url.includes('/trends')) {
    Taro.switchTab({ url });
    return;
  }
  Taro.navigateTo({ url });
}
