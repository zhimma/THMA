import Taro from '@tarojs/taro';
import { getSession } from '@/store/session';
import type { Material } from '@/types/domain';
import { isH5 } from '@/utils/platform';

const API_BASE = '/api/v1';

interface ChooseMessageFileResult {
  tempFiles?: Array<{
    path: string;
    name?: string;
    size?: number;
    type?: string;
  }>;
}

export async function chooseUploadFile() {
  if (!isH5 && typeof Taro.chooseMessageFile === 'function') {
    const result = (await Taro.chooseMessageFile({
      count: 1,
      type: 'file'
    })) as ChooseMessageFileResult;
    const file = result.tempFiles?.[0];
    if (!file?.path) throw new Error('No file selected');
    return file;
  }

  const result = await Taro.chooseImage({
    count: 1,
    sourceType: ['album', 'camera']
  });
  const path = result.tempFilePaths[0];
  if (!path) throw new Error('No image selected');
  return { path, name: 'health-material.jpg' };
}

export async function uploadMaterial(filePath: string, familyMemberId?: string) {
  const { token } = getSession();
  const response = await Taro.uploadFile({
    url: `${API_BASE}/materials/upload`,
    filePath,
    name: 'file',
    header: token ? { Authorization: `Bearer ${token}` } : undefined,
    formData: familyMemberId ? { family_member_id: familyMemberId } : undefined
  });

  if (response.statusCode < 200 || response.statusCode >= 300) {
    throw new Error(`Upload failed: ${response.statusCode}`);
  }

  const body = response.data ? JSON.parse(response.data) : {};
  return (body.data || body) as Material;
}
