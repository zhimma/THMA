import React, { useMemo, useState } from 'react';
import { Button, Input, ScrollView, Text, View } from '@tarojs/components';
import Taro, { useDidShow } from '@tarojs/taro';
import { GPage } from '@/components';
import { api } from '@/services/api';
import { getSession, requireLogin } from '@/store/session';
import type { AgentChatResult, AgentEvidence, AgentSuggestedAction } from '@/types/domain';
import { showToast } from '@/utils/platform';
import './index.scss';

type ChatItem = {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  intent?: string;
  runId?: string;
  evidence?: AgentEvidence[];
  actions?: AgentSuggestedAction[];
};

const quickPrompts = ['我的尿酸最近怎么样？', '我有哪些待确认？', '记录今天血压 124/78'];

export default function AssistantPage() {
  const [sessionId, setSessionId] = useState('');
  const [input, setInput] = useState('');
  const [sending, setSending] = useState(false);
  const [messages, setMessages] = useState<ChatItem[]>([
    {
      id: 'welcome',
      role: 'assistant',
      content: '我是你的健康管理 Agent。可以查询指标趋势、查看待确认归档，也可以记录新的健康数据。'
    }
  ]);

  const scrollIntoView = useMemo(() => `msg-${messages[messages.length - 1]?.id || 'welcome'}`, [messages]);

  useDidShow(() => {
    requireLogin();
  });

  async function sendMessage(text: string) {
    const content = text.trim();
    if (!content || sending) return;

    const userItem: ChatItem = {
      id: `u-${Date.now()}`,
      role: 'user',
      content
    };
    setMessages((items) => [...items, userItem]);
    setInput('');
    setSending(true);

    try {
      const result = await api.agentChat({
        session_id: sessionId,
        family_member_id: getSession().currentMember?.id,
        message: content
      });
      setSessionId(result.session_id);
      setMessages((items) => [...items, toAssistantMessage(result)]);
    } catch (error) {
      setMessages((items) => [
        ...items,
        {
          id: `e-${Date.now()}`,
          role: 'assistant',
          content: error instanceof Error ? error.message : 'Agent 暂时无法响应，请稍后重试。'
        }
      ]);
      showToast(error instanceof Error ? error.message : '发送失败');
    } finally {
      setSending(false);
    }
  }

  function handleAction(action: AgentSuggestedAction) {
    if (action.type === 'open_archive') {
      Taro.navigateTo({ url: '/pages/archive/index' });
      return;
    }
    if (action.type === 'open_trends') {
      Taro.switchTab({ url: '/pages/trends/index' });
      return;
    }
    if (action.type === 'open_records') {
      Taro.switchTab({ url: '/pages/records/list/index' });
      return;
    }
    if (action.type === 'record_metric') {
      setInput('记录今天');
      return;
    }
    showToast(action.label || '功能建设中');
  }

  return (
    <GPage title='AI健康助手' subtitle='对话式理解 · 实时解析 · 智能归档'>
      <View className='assistant'>
        <ScrollView
          className='assistant__messages'
          scrollY
          scrollWithAnimation
          scrollIntoView={scrollIntoView}
        >
          {messages.map((item) => (
            <View id={`msg-${item.id}`} key={item.id} className={`assistant__message assistant__message--${item.role}`}>
              <View className='assistant__bubble'>
                {item.intent ? <Text className='assistant__intent'>{intentLabel(item.intent)}</Text> : null}
                <Text className='assistant__text'>{item.content}</Text>
                {item.evidence?.length ? (
                  <View className='assistant__evidence'>
                    {item.evidence.slice(0, 4).map((evidence, index) => (
                      <View key={`${evidence.type}-${evidence.id || index}`} className='assistant__evidenceItem'>
                        <Text className='assistant__evidenceType'>{evidenceLabel(evidence.type)}</Text>
                        <Text className='assistant__evidenceTitle'>{evidence.title || evidence.id || '健康证据'}</Text>
                      </View>
                    ))}
                  </View>
                ) : null}
                {item.actions?.length ? (
                  <View className='assistant__actions'>
                    {item.actions.map((action) => (
                      <Button key={`${item.id}-${action.type}`} className='assistant__action' onClick={() => handleAction(action)}>
                        {action.label}
                      </Button>
                    ))}
                  </View>
                ) : null}
              </View>
            </View>
          ))}
          {sending ? (
            <View id='msg-loading' className='assistant__message assistant__message--assistant'>
              <View className='assistant__bubble assistant__bubble--loading'>
                <Text>正在分析...</Text>
              </View>
            </View>
          ) : null}
        </ScrollView>

        <View className='assistant__quick'>
          {quickPrompts.map((prompt) => (
            <Button key={prompt} className='assistant__quickButton' disabled={sending} onClick={() => sendMessage(prompt)}>
              {prompt}
            </Button>
          ))}
        </View>

        <View className='assistant__composer'>
          <Input
            className='assistant__input'
            value={input}
            confirmType='send'
            placeholder='输入健康问题或记录，例如：记录今天尿酸 520'
            onInput={(event) => setInput(event.detail.value)}
            onConfirm={() => sendMessage(input)}
          />
          <Button className='assistant__send' disabled={sending || !input.trim()} onClick={() => sendMessage(input)}>
            发送
          </Button>
        </View>
      </View>
    </GPage>
  );
}

function toAssistantMessage(result: AgentChatResult): ChatItem {
  return {
    id: result.run_id || `a-${Date.now()}`,
    role: 'assistant',
    content: result.answer,
    intent: result.intent,
    runId: result.run_id,
    evidence: result.evidence || [],
    actions: result.suggested_actions || []
  };
}

function intentLabel(intent: string) {
  const labels: Record<string, string> = {
    query_trend: '指标趋势',
    archive_confirm: '待确认归档',
    record_metric: '健康记录',
    general_health_qa: '健康问答'
  };
  return labels[intent] || intent;
}

function evidenceLabel(type: string) {
  const labels: Record<string, string> = {
    metric_record: '指标',
    archive_draft: '待确认',
    health_source_material: '材料',
    health_record: '档案'
  };
  return labels[type] || '证据';
}
