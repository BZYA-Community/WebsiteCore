import { markRaw, reactive, type VNodeChild } from 'vue';

/* ---------- toast ---------- */
export type ToastType = 'success' | 'error' | 'warning' | 'info' | 'loading';
export interface Toast {
  id: number;
  type: ToastType;
  content: string;
}
export interface ToastHandle {
  destroy: () => void;
}
export const toasts = reactive<Toast[]>([]);
let seed = 0;

function push(type: ToastType, content: unknown, options: { duration?: number } = {}): ToastHandle {
  const text = String(content ?? '');
  // A repeated message refreshes the one already on screen instead of stacking.
  const same = toasts.findIndex((toast) => toast.type === type && toast.content === text);
  if (same >= 0) toasts.splice(same, 1);
  const id = ++seed;
  toasts.push({ id, type, content: text });
  if (toasts.length > 3) toasts.shift();
  const destroy = () => {
    const index = toasts.findIndex((toast) => toast.id === id);
    if (index >= 0) toasts.splice(index, 1);
  };
  const duration = options.duration ?? (type === 'loading' ? 0 : type === 'error' ? 4500 : 2800);
  if (duration > 0) window.setTimeout(destroy, duration);
  return { destroy };
}

export const toast = {
  success: (content: unknown, options?: { duration?: number }) => push('success', content, options),
  error: (content: unknown, options?: { duration?: number }) => push('error', content, options),
  warning: (content: unknown, options?: { duration?: number }) => push('warning', content, options),
  info: (content: unknown, options?: { duration?: number }) => push('info', content, options),
  loading: (content: unknown, options?: { duration?: number }) => push('loading', content, options),
};
export type MessageApi = typeof toast;
export const useMessage = (): MessageApi => toast;

/* ---------- dialog ---------- */
export interface DialogOptions {
  title?: string;
  content?: string | (() => VNodeChild);
  positiveText?: string;
  negativeText?: string;
  /** Return false (or a promise of false) to keep the dialog open. */
  onPositiveClick?: () => unknown;
  onNegativeClick?: () => unknown;
  onClose?: () => unknown;
  danger?: boolean;
}
export interface DialogItem extends DialogOptions {
  id: number;
  type: 'success' | 'warning' | 'error' | 'info';
  open: boolean;
  loading: boolean;
}
export const dialogs = reactive<DialogItem[]>([]);

function openDialog(type: DialogItem['type'], options: DialogOptions) {
  const item = reactive<DialogItem>({ ...markRaw(options), id: ++seed, type, open: true, loading: false });
  dialogs.push(item);
  return { destroy: () => closeDialog(item) };
}
export function closeDialog(item: DialogItem) {
  item.open = false;
  window.setTimeout(() => {
    const index = dialogs.findIndex((dialog) => dialog.id === item.id);
    if (index >= 0) dialogs.splice(index, 1);
  }, 260);
}
export const dialog = {
  success: (options: DialogOptions) => openDialog('success', options),
  info: (options: DialogOptions) => openDialog('info', options),
  warning: (options: DialogOptions) => openDialog('warning', options),
  error: (options: DialogOptions) => openDialog('error', options),
};
export type DialogApi = typeof dialog;
export const useDialog = (): DialogApi => dialog;
