import type { VNodeChild } from 'vue';

export interface MenuOption {
  key: string;
  label?: string;
  icon?: unknown;
  danger?: boolean;
  disabled?: boolean;
  checked?: boolean;
  type?: 'divider';
}
export interface SelectOption {
  label: string;
  value: string | number;
  disabled?: boolean;
  description?: string;
}
export interface MentionOption {
  label: string;
  value: string;
  avatar?: string;
}
export interface TabOption {
  label: string;
  value: string | number;
  count?: number;
  disabled?: boolean;
  icon?: unknown;
}
export interface UploadFileInfo {
  id: string;
  name: string;
  status: 'pending' | 'uploading' | 'finished' | 'error' | 'removed';
  percentage?: number | null;
  file?: File | null;
  url?: string | null;
  thumbnailUrl?: string | null;
  type?: string | null;
}
export interface UploadInst {
  open: () => void;
  clear: () => void;
  add: (files: File[]) => Promise<void>;
  remove: (file: UploadFileInfo) => Promise<void>;
}
export type UploadOnFinish = (options: {
  file: UploadFileInfo;
  event?: ProgressEvent;
}) => UploadFileInfo | undefined | void;

export interface FormItemRule {
  required?: boolean;
  message?: string;
  trigger?: string | string[];
  validator?: (rule: FormItemRule, value: string) => boolean | Error | Promise<void>;
}
export interface FormInst {
  validate: () => Promise<void>;
  restoreValidation: () => void;
}
export interface Focusable {
  focus: () => void;
}
export interface TableColumn<T = Record<string, unknown>> {
  key?: string;
  title?: string;
  type?: 'selection';
  width?: number;
  minWidth?: number;
  align?: 'left' | 'center' | 'right';
  ellipsis?: boolean | object;
  className?: string;
  disabled?: (row: T) => boolean;
  render?: (row: T, index: number) => VNodeChild;
}
export type Tone = 'accent' | 'neutral' | 'red' | 'orange' | 'blue';
