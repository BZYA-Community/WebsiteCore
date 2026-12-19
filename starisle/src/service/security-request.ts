import { api } from './client';

// Narrow adapter for web/src/utils/account-security.ts only. That module
// expects the unwrapped response body and a JSON GET or POST.
export function request<D extends object = object, T = unknown>({
  url,
  data,
  method,
}: {
  url: string;
  method?: 'POST';
  data?: D;
}): Promise<T> {
  if (
    !/^\/v1\/(?:auth\/(?:passkey\/(?:start|finish)|totp)|user\/security(?:\/[a-z]+\/[a-z]+)?)$/.test(
      url,
    )
  )
    throw new Error('Unexpected account route');
  if ((method === 'POST') !== (data !== undefined))
    throw new Error('Unexpected account request');
  return api<T>(url.slice(4), data);
}
