import { computed } from 'vue';
import type { CustomUIConfig } from '@/api/custom-ui';
import { useStoreCustomUI } from '@/store/customUI';
import '@/design/appearance.css';

/** Widest the content may grow; without a choice it is `--content-max`, the same as standard. */
const widths = { narrow: '1080px', standard: '1440px', wide: '1760px' };
/** Square is the house style, so `sharp` only states the default. */
const radii = {
  sharp: {},
  soft: { '--r-xs': '3px', '--r-sm': '5px', '--r-md': '8px', '--r-lg': '10px', '--r-xl': '12px', '--r-2xl': '16px' },
  rounded: { '--r-xs': '6px', '--r-sm': '10px', '--r-md': '16px', '--r-lg': '22px', '--r-xl': '26px', '--r-2xl': '32px' },
};
// The page and what lies on it are one sheet: there are no cards to set apart.
const paper = {
  '--sea': '#efe6d7', '--surface': '#efe6d7', '--surface-2': '#e8ddcb', '--surface-3': '#e1d4be', '--glass-bg': '#efe6d7',
  '--label': '#2b2118', '--label-2': '#4a3b2e', '--label-3': '#66533f', '--label-4': '#a08d74',
  '--line': 'rgb(43 33 24 / 0.18)', '--line-strong': 'rgb(43 33 24 / 0.42)',
};

type RGB = [number, number, number];
const parse = (hex: string): RGB => [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16)) as RGB;
const luminance = (rgb: RGB) => {
  const [r, g, b] = rgb.map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const css = (rgb: RGB) => `rgb(${rgb.map(Math.round).join(' ')})`;
const mix = (rgb: RGB, other: number, amount: number) => rgb.map((v) => v + (other - v) * amount) as RGB;

/**
 * The accent is a plane that ink is printed on, so a dark choice is raised in
 * its own hue until ink reads on it. Light choices are used exactly as given.
 */
function plane(rgb: RGB): RGB {
  let light = rgb;
  if (luminance(light) >= 0.46) return light;
  const gain = Math.min(1.6, 255 / Math.max(...light, 1));
  light = light.map((v) => v * gain) as RGB;
  while (luminance(light) < 0.46) light = mix(light, 255, 0.06);
  return light;
}
export const accentPlane = (hex: string) => css(plane(parse(hex)));

/** Maps a member's saved appearance JSON onto design tokens. */
export function useAppearance() {
  const store = useStoreCustomUI();
  return computed<Record<string, string>>(() => {
    // `preview` is the unsaved draft from Settings; undefined means "nothing being edited".
    const config: CustomUIConfig | null = store.preview === undefined ? store.preference.config : store.preview;
    if (!config) return {};
    const vars: Record<string, string> = {};
    if (config.contentWidth) vars['--appearance-max-width'] = widths[config.contentWidth];
    if (config.surfaceStyle === 'paper') Object.assign(vars, paper);
    if (config.radius) Object.assign(vars, radii[config.radius]);
    if (config.density === 'compact') Object.assign(vars, { '--control': '36px', '--control-lg': '44px', '--control-sm': '28px', '--s-5': '16px', '--row-h': '48px' });
    if (config.accentLight && /^#[\da-f]{6}$/i.test(config.accentLight)) {
      const chosen = parse(config.accentLight);
      const accent = plane(chosen);
      // Text in the chosen colour must stay readable on white and on paper.
      const ground = config.surfaceStyle === 'paper' ? luminance(parse(paper['--surface'])) : 1;
      let ink = chosen;
      while ((ground + 0.05) / (luminance(ink) + 0.05) < 4.6) ink = mix(ink, 0, 0.06);
      const strong = mix(accent, 0, 0.1);
      Object.assign(vars, {
        '--accent': css(accent), '--accent-strong': css(strong), '--accent-ink': css(ink),
        // Fills drawn from the green ramp follow the chosen colour too.
        '--mint-25': css(mix(accent, 255, 0.92)), '--mint-50': css(mix(accent, 255, 0.82)), '--mint-100': css(mix(accent, 255, 0.64)), '--mint-200': css(mix(accent, 255, 0.36)),
        '--mint-300': css(accent), '--mint-400': css(strong), '--mint-500': css(mix(accent, 0, 0.36)), '--mint-600': css(ink),
        '--mint-700': css(ink), '--mint-800': css(mix(ink, 0, 0.25)), '--mint-900': css(mix(ink, 0, 0.5)),
      });
    }
    return vars;
  });
}
