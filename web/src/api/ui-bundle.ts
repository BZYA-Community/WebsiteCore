import { request } from '@/utils/request';

export interface UIBundle {
  id: string;
  bytes: number;
  files: number;
  default_home: boolean;
}

interface UIBundleResponse {
  bundle: UIBundle | null;
}

export const uiBundleMaxMiB = 12;
export const uiBundleMaxBytes = uiBundleMaxMiB * 1024 * 1024;
const path = '/v1/user/ui-bundle';

export function getUIBundle() {
  return request<never, UIBundleResponse>({ method: 'GET', url: path, timeout: 4000 });
}

export function uploadUIBundle(file: File) {
  return request<File, UIBundleResponse>({
    method: 'PUT',
    url: path,
    headers: { 'Content-Type': 'application/zip' },
    data: file,
  });
}

export function updateUIBundlePreference(defaultHome: boolean) {
  return request<{ default_home: boolean }, UIBundleResponse>({
    method: 'PUT',
    url: path + '/preference',
    data: { default_home: defaultHome },
  });
}

export function deleteUIBundle() {
  return request<never, UIBundleResponse>({ method: 'DELETE', url: path });
}

export function uiBundleEntryURL(bundleID: string) {
  const base = (import.meta.env.VITE_HOST || '').replace(/\/+$/, '');
  return `${base}/v1/ui-bundle/${encodeURIComponent(bundleID)}/index.html`;
}
