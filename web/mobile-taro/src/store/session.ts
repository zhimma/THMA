import Taro from '@tarojs/taro';
import type { FamilyMember, User } from '@/types/domain';

const TOKEN_KEY = 'grove_token';
const REFRESH_TOKEN_KEY = 'grove_refresh_token';
const USER_KEY = 'grove_user';
const MEMBER_KEY = 'grove_current_family_member';

export interface SessionSnapshot {
  token: string;
  refreshToken: string;
  user?: User;
  currentMember?: FamilyMember;
}

export function getSession(): SessionSnapshot {
  return {
    token: Taro.getStorageSync(TOKEN_KEY) || '',
    refreshToken: Taro.getStorageSync(REFRESH_TOKEN_KEY) || '',
    user: Taro.getStorageSync(USER_KEY) || undefined,
    currentMember: Taro.getStorageSync(MEMBER_KEY) || undefined
  };
}

export function setTokens(token: string, refreshToken: string) {
  Taro.setStorageSync(TOKEN_KEY, token);
  Taro.setStorageSync(REFRESH_TOKEN_KEY, refreshToken);
}

export function setUser(user?: User) {
  if (user) Taro.setStorageSync(USER_KEY, user);
  else Taro.removeStorageSync(USER_KEY);
}

export function setCurrentMember(member?: FamilyMember) {
  if (member) Taro.setStorageSync(MEMBER_KEY, member);
  else Taro.removeStorageSync(MEMBER_KEY);
}

export function clearSession() {
  Taro.removeStorageSync(TOKEN_KEY);
  Taro.removeStorageSync(REFRESH_TOKEN_KEY);
  Taro.removeStorageSync(USER_KEY);
  Taro.removeStorageSync(MEMBER_KEY);
}

export function requireLogin() {
  const { token } = getSession();
  if (!token) {
    Taro.redirectTo({ url: '/pages/login/index' });
    return false;
  }
  return true;
}
