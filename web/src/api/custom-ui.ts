import { request } from '@/utils/request';

export interface CustomUIConfig {
  version: 1;
  accentLight?: string;
  accentDark?: string;
  surfaceStyle?: 'paper';
  contentWidth?: 'narrow' | 'standard' | 'wide';
  density?: 'compact' | 'comfortable';
  radius?: 'sharp' | 'soft' | 'rounded';
}

export interface CustomUIPreference {
  config: CustomUIConfig | null;
  shared: boolean;
}

export const customUIFileLimit = 4096;

const allowedValues = {
  contentWidth: ['narrow', 'standard', 'wide'],
  density: ['compact', 'comfortable'],
  radius: ['sharp', 'soft', 'rounded'],
  surfaceStyle: ['paper'],
} as const;

export function customUIFromJSON(text: string): CustomUIConfig {
  if (new TextEncoder().encode(text).length > customUIFileLimit) throw new Error('Invalid appearance file');
  const value: unknown = JSON.parse(text);
  if (!value || typeof value !== 'object' || Array.isArray(value) || !('version' in value) || value.version !== 1) {
    throw new Error('Invalid appearance file');
  }
  for (const [key, field] of Object.entries(value)) {
    if (key === 'version') continue;
    if (key === 'accentLight' || key === 'accentDark') {
      if (typeof field === 'string' && /^#[a-fA-F0-9]{6}$/.test(field)) continue;
    } else if (Object.prototype.hasOwnProperty.call(allowedValues, key)) {
      const options: readonly string[] = allowedValues[key as keyof typeof allowedValues];
      if (typeof field === 'string' && options.includes(field)) continue;
    }
    throw new Error('Invalid appearance file');
  }
  return value as CustomUIConfig;
}

export const getCustomUI = () => request<never, CustomUIPreference>({ method: 'GET', url: '/v1/user/ui-config' });

export const updateCustomUI = (data: CustomUIPreference) =>
  request<CustomUIPreference, CustomUIPreference>({ method: 'PUT', url: '/v1/user/ui-config', data });

export const getSharedCustomUI = (username: string) =>
  request<never, CustomUIPreference>({ method: 'GET', url: '/v1/user/ui-config/shared', params: { username } });
