import React, { useState } from 'react';
import { Input, Text, View } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { GButton, GCard, GPage } from '@/components';
import { api } from '@/services/api';
import { setTokens, setUser } from '@/store/session';
import { showToast } from '@/utils/platform';
import './index.scss';

export default function LoginPage() {
  const [phone, setPhone] = useState('');
  const [code, setCode] = useState('');
  const [sending, setSending] = useState(false);
  const [loggingIn, setLoggingIn] = useState(false);

  const normalizedPhone = phone.trim();
  const normalizedCode = code.trim();
  const phoneValid = /^1[3-9]\d{9}$/.test(normalizedPhone);
  const codeReady = normalizedCode.length >= 4;

  async function sendCode() {
    if (!phoneValid) return showToast('请输入正确的手机号');
    setSending(true);
    try {
      await api.sendSmsCode(normalizedPhone);
      showToast('验证码已发送', 'success');
    } catch (error) {
      showToast(error instanceof Error ? error.message : '发送验证码失败');
    } finally {
      setSending(false);
    }
  }

  async function login() {
    if (!phoneValid) return showToast('请输入正确的手机号');
    if (!codeReady) return showToast('请输入验证码');
    setLoggingIn(true);
    try {
      const result = await api.login(normalizedPhone, normalizedCode);
      setTokens(result.token, result.refresh_token);
      setUser(result.user);
      Taro.switchTab({ url: '/pages/home/index' });
    } catch (error) {
      showToast(error instanceof Error ? error.message : '登录失败');
    } finally {
      setLoggingIn(false);
    }
  }

  return (
    <GPage title='AI健康助手' subtitle='手机号登录后可测试健康资料解析、确认归档和趋势查看'>
      <GCard>
        <View className='login__form'>
          <View className='login__field'>
            <Text className='login__label'>手机号</Text>
            <Input
              className='login__input'
              type='number'
              maxlength={11}
              placeholder='请输入手机号'
              value={phone}
              onInput={(event) => setPhone(event.detail.value)}
            />
          </View>
          <View className='login__field'>
            <Text className='login__label'>验证码</Text>
            <View className='login__codeRow'>
              <Input
                className='login__input login__input--code'
                type='number'
                maxlength={6}
                placeholder='请输入验证码'
                value={code}
                onInput={(event) => setCode(event.detail.value)}
              />
              <GButton variant='secondary' disabled={sending || !phoneValid} onClick={sendCode}>
                {sending ? '发送中' : '获取验证码'}
              </GButton>
            </View>
          </View>
        </View>
        <View className='login__actions'>
          <GButton disabled={loggingIn || !phoneValid || !codeReady} onClick={login}>
            {loggingIn ? '登录中' : '登录'}
          </GButton>
        </View>
      </GCard>
      <View className='login__notice'>
        <Text className='login__noticeTitle'>确认后归档</Text>
        <View className='login__noticeIcon' />
        <Text className='login__note'>
          AI 解析结果会先进入待确认归档，确认后才写入正式健康档案。
        </Text>
      </View>
    </GPage>
  );
}
