import pluginVue from 'eslint-plugin-vue';
// ESLint flat config — 强度等级: 中等
// Vue: strongly-recommended (base < essential < strongly-recommended < recommended 中取中档)
// TS:  recommended (非 strict)
import globals from 'globals';
import tseslint from 'typescript-eslint';
import vueParser from 'vue-eslint-parser';
import { webConfig } from '../web/scripts/eslint-config.mjs';

export default [
  { ignores: ['service-dist/**'] },
  ...webConfig({ pluginVue, globals, tseslint, vueParser }),
];
