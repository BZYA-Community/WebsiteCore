import { request } from '@/utils/request';

export interface HostedImage {
  url: string;
  width: number;
  height: number;
}

export function uploadImage(file: File): Promise<HostedImage> {
  const data = new FormData();
  data.append('file', file);
  return request({ method: 'post', url: '/v1/image-host', data });
}
