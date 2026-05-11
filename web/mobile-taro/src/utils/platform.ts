import Taro from '@tarojs/taro';

export const isH5 = process.env.TARO_ENV === 'h5';

export function showToast(title: string, icon: 'success' | 'error' | 'none' = 'none') {
  Taro.showToast({ title, icon, duration: 1800 });
}

export function formatDate(value?: string) {
  if (!value) return 'Unknown date';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value.slice(0, 10);
  return `${date.getFullYear()}-${`${date.getMonth() + 1}`.padStart(2, '0')}-${`${date.getDate()}`.padStart(2, '0')}`;
}

export function getRouteParam(name: string) {
  const instance = Taro.getCurrentInstance();
  const value = instance.router?.params?.[name];
  return typeof value === 'string' ? value : '';
}
