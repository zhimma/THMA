import React from 'react';
import { Button, ScrollView, Text, View } from '@tarojs/components';
import Taro from '@tarojs/taro';
import type {
  ArchiveDraft,
  FamilyMember,
  HealthRecord,
  StatusKind
} from '@/types/domain';
import { formatDate } from '@/utils/platform';
import './index.scss';

type Children = React.ReactNode;

export function GPage(props: {
  title?: string;
  subtitle?: string;
  children: Children;
  scroll?: boolean;
}) {
  const content = (
    <View className='g-page__inner'>
      {props.title ? (
        <View className='g-page__header'>
          <Text className='g-page__title'>{props.title}</Text>
          {props.subtitle ? <Text className='g-page__subtitle'>{props.subtitle}</Text> : null}
        </View>
      ) : null}
      {props.children}
    </View>
  );

  if (props.scroll === false) return <View className='g-page'>{content}</View>;
  return (
    <ScrollView className='g-page' scrollY enhanced showScrollbar={false}>
      {content}
    </ScrollView>
  );
}

export function GCard(props: {
  title?: string;
  meta?: string;
  actionText?: string;
  onAction?: () => void;
  children: Children;
  tone?: 'default' | 'soft';
}) {
  return (
    <View className={`g-card ${props.tone === 'soft' ? 'g-card--soft' : ''}`}>
      {props.title || props.meta || props.actionText ? (
        <View className='g-card__head'>
          <View className='g-card__headText'>
            {props.title ? <Text className='g-card__title'>{props.title}</Text> : null}
            {props.meta ? <Text className='g-card__meta'>{props.meta}</Text> : null}
          </View>
          {props.actionText ? (
            <Button className='g-linkButton' onClick={props.onAction}>
              {props.actionText}
            </Button>
          ) : null}
        </View>
      ) : null}
      {props.children}
    </View>
  );
}

export function GStatusTag(props: { kind?: StatusKind | string; children: Children }) {
  const kind = normalizeStatus(props.kind);
  return <Text className={`g-status g-status--${kind}`}>{props.children}</Text>;
}

export function GMemberChip(props: {
  member: FamilyMember;
  active?: boolean;
  onClick?: () => void;
}) {
  return (
    <Button
      className={`g-memberChip ${props.active ? 'g-memberChip--active' : ''}`}
      onClick={props.onClick}
    >
      <Text className='g-memberChip__name'>{props.member.name}</Text>
      {props.member.relationship ? (
        <Text className='g-memberChip__rel'>{props.member.relationship}</Text>
      ) : null}
    </Button>
  );
}

export function GButton(props: {
  children: Children;
  onClick?: () => void;
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
  disabled?: boolean;
}) {
  const disabled = Boolean(props.disabled);

  return (
    <Button
      className={`g-button g-button--${props.variant || 'primary'} ${
        disabled ? 'g-button--disabled' : ''
      }`}
      disabled={disabled}
      onClick={props.onClick}
    >
      {props.children}
    </Button>
  );
}

export function GSegmentedControl<T extends string>(props: {
  value: T;
  options: Array<{ label: string; value: T }>;
  onChange: (value: T) => void;
}) {
  return (
    <View className='g-segmented'>
      {props.options.map((option) => (
        <Button
          key={option.value}
          className={`g-segmented__item ${
            props.value === option.value ? 'g-segmented__item--active' : ''
          }`}
          onClick={() => props.onChange(option.value)}
        >
          {option.label}
        </Button>
      ))}
    </View>
  );
}

export function RecordRow(props: { record: HealthRecord; onClick?: () => void }) {
  const value = [props.record.value, props.record.unit].filter(Boolean).join(' ');
  return (
    <Button className='recordRow' onClick={props.onClick}>
      <View className='recordRow__main'>
        <Text className='recordRow__title'>{props.record.title}</Text>
        <Text className='recordRow__meta'>
          {props.record.category || '健康记录'} · {formatDate(props.record.occurred_at)}
        </Text>
        {props.record.source_name ? (
          <Text className='recordRow__source'>来源：{props.record.source_name}</Text>
        ) : null}
      </View>
      <View className='recordRow__side'>
        {value ? <Text className='recordRow__value'>{value}</Text> : null}
        {props.record.status ? <GStatusTag kind={props.record.status}>{props.record.status}</GStatusTag> : null}
      </View>
    </Button>
  );
}

export function DraftCard(props: {
  draft: ArchiveDraft;
  onConfirm?: () => void;
  onEditConfirm?: () => void;
  onIgnore?: () => void;
}) {
  return (
    <GCard>
      <View className='draftCard'>
        <View className='draftCard__top'>
          <Text className='draftCard__title'>{props.draft.title}</Text>
          <GStatusTag kind='pending'>{props.draft.status || '待确认'}</GStatusTag>
        </View>
        {props.draft.summary ? <Text className='draftCard__summary'>{props.draft.summary}</Text> : null}
        <View className='draftCard__metaRow'>
          <Text className='draftCard__meta'>{props.draft.source_name || '未知来源'}</Text>
          {props.draft.confidence ? (
            <Text className='draftCard__meta'>可信度 {Math.round(props.draft.confidence * 100)}%</Text>
          ) : null}
        </View>
        <View className='draftCard__actions'>
          <GButton variant='secondary' onClick={props.onEditConfirm}>
            编辑
          </GButton>
          <GButton variant='ghost' onClick={props.onIgnore}>
            忽略
          </GButton>
          <GButton onClick={props.onConfirm}>确认归档</GButton>
        </View>
      </View>
    </GCard>
  );
}

export function MetricCard(props: {
  title: string;
  value: string;
  unit?: string;
  status?: string;
  caption?: string;
}) {
  return (
    <View className='metricCard'>
      <Text className='metricCard__title'>{props.title}</Text>
      <View className='metricCard__valueRow'>
        <Text className='metricCard__value'>{props.value}</Text>
        {props.unit ? <Text className='metricCard__unit'>{props.unit}</Text> : null}
      </View>
      <View className='metricCard__bottom'>
        {props.status ? <GStatusTag kind={props.status}>{props.status}</GStatusTag> : null}
        {props.caption ? <Text className='metricCard__caption'>{props.caption}</Text> : null}
      </View>
    </View>
  );
}

export function EmptyState(props: { title: string; body?: string; actionText?: string; onAction?: () => void }) {
  return (
    <View className='emptyState'>
      <View className='emptyState__mark' />
      <Text className='emptyState__title'>{props.title}</Text>
      {props.body ? <Text className='emptyState__body'>{props.body}</Text> : null}
      {props.actionText ? (
        <GButton variant='secondary' onClick={props.onAction}>
          {props.actionText}
        </GButton>
      ) : null}
    </View>
  );
}

export function SkeletonState(props: { rows?: number }) {
  const rows = Array.from({ length: props.rows || 3 });
  return (
    <View className='skeleton'>
      {rows.map((_, index) => (
        <View key={index} className='skeleton__row' />
      ))}
    </View>
  );
}

export function EvidenceLink(props: { url?: string; label?: string }) {
  if (!props.url) return null;
  return (
    <Button
      className='evidenceLink'
      onClick={() => {
        Taro.setClipboardData({ data: props.url || '' });
      }}
    >
      {props.label || '复制来源链接'}
    </Button>
  );
}

function normalizeStatus(status?: StatusKind | string): StatusKind {
  const value = `${status || ''}`.toLowerCase();
  if (['ok', 'stable', 'normal', 'confirmed'].some((item) => value.includes(item))) return 'ok';
  if (['high', 'low', 'watch', 'review', 'warning'].some((item) => value.includes(item))) return 'warning';
  if (['danger', 'critical', 'urgent'].some((item) => value.includes(item))) return 'danger';
  if (['pending', 'confirm', 'parse'].some((item) => value.includes(item))) return 'pending';
  if (['info', 'notice'].some((item) => value.includes(item))) return 'info';
  return 'muted';
}
