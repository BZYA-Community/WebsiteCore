import type { BadgeStyle } from '../data/catalog';

export type BadgeDraft = BadgeStyle & { mode: 'auto' | 'hidden' | 'custom' };

export function badgeDraft(current?: BadgeStyle, operator = false): BadgeDraft {
  return {
    mode: current?.hidden ? 'hidden' : current ? 'custom' : 'auto',
    label: current?.label || '',
    color: current?.color || '#6242A0',
    priority: current?.priority || (operator ? 100 : 50),
  };
}
export function badgeValue(
  draft: BadgeDraft,
  name: string,
): BadgeStyle | undefined {
  if (draft.mode === 'auto') return;
  if (draft.mode === 'hidden')
    return { label: '', color: '', priority: draft.priority, hidden: true };
  return {
    label: draft.label.trim() || Array.from(name.trim()).slice(0, 24).join(''),
    color: draft.color.toUpperCase(),
    priority: draft.priority,
  };
}

export function badgeChange(
  draft: BadgeDraft,
  name: string,
  current?: BadgeStyle,
) {
  const badge = badgeValue(draft, name);
  if (
    current?.label === badge?.label &&
    current?.color === badge?.color &&
    current?.priority === badge?.priority &&
    !!current?.hidden === !!badge?.hidden
  )
    return;
  return { mode: draft.mode, badge, expected: current };
}
