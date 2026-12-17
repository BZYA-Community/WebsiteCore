import type { InjectionKey, Ref } from 'vue';
import type { FormItemRule } from './types';

export const formKey: InjectionKey<{
  errors: Record<string, string>;
  rules: Ref<Record<string, FormItemRule | FormItemRule[]>>;
  check: (path: string) => Promise<boolean>;
}> = Symbol('s-form');
