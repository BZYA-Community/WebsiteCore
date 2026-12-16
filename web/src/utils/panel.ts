import type { PanelKind, PanelSpec } from '@/api/community';

export const PANEL_CONTENT = 10;
const KINDS: PanelKind[] = ['poll', 'question', 'team', 'update'];

/** Reads a stored panel. Anything unexpected is treated as no panel at all. */
export function parsePanel(raw: string): PanelSpec | undefined {
  try {
    const spec = JSON.parse(raw) as PanelSpec;
    if (!spec || !KINDS.includes(spec.kind)) return undefined;
    if (spec.kind === 'poll' && !(Array.isArray(spec.options) && spec.options.length > 1)) return undefined;
    if (spec.kind === 'team' && !(Array.isArray(spec.roles) && spec.roles.length)) return undefined;
    return spec;
  } catch {
    return undefined;
  }
}

export function panelOf(post: Pick<Item.PostProps, 'contents'>): PanelSpec | undefined {
  const block = (post.contents ?? []).find((content) => Number(content.type) === PANEL_CONTENT);
  return block && parsePanel(block.content);
}

/** Everything written into a panel, for places that only show text. */
export const panelWords = (spec: PanelSpec) => [...(spec.options ?? []), ...(spec.roles ?? []).map((role) => `${role.name} × ${role.seats}`), ...(spec.version ? [spec.version] : [])];

/* ---------- writing one ---------- */
export interface PanelLine { key: number; text: string; seats: number }
export interface PanelDraft { kind: PanelKind; options: PanelLine[]; roles: PanelLine[]; multiple: boolean; days: number; version: string; projectId: number; projectTitle: string }
let keys = 0;
export const panelLine = (): PanelLine => ({ key: ++keys, text: '', seats: 1 });
export const newPanelDraft = (kind: PanelKind, project?: { id: number; title: string }): PanelDraft => ({
  kind, options: [panelLine(), panelLine()], roles: [panelLine()], multiple: false, days: kind === 'team' ? 14 : 3, version: '', projectId: project?.id ?? 0, projectTitle: project?.title ?? '',
});

/** The panel as the server takes it, or the key of what is still wrong. */
export function buildPanel(draft: PanelDraft): PanelSpec | string {
  const spec: PanelSpec = { kind: draft.kind };
  if (draft.kind === 'question') return spec;
  if (draft.kind === 'update') return { ...spec, project_id: draft.projectId, ...(draft.version.trim() && { version: draft.version.trim() }) };
  const lines = (draft.kind === 'poll' ? draft.options : draft.roles).map((item) => ({ ...item, text: item.text.trim() })).filter((item) => item.text);
  if (new Set(lines.map((item) => item.text)).size !== lines.length) return 'panel.error.repeated';
  if (draft.kind === 'poll') {
    if (lines.length < 2) return 'panel.error.options';
    spec.options = lines.map((item) => item.text);
    if (draft.multiple) spec.multiple = true;
  } else {
    if (!lines.length) return 'panel.error.roles';
    spec.roles = lines.map((item) => ({ name: item.text, seats: Math.max(1, item.seats || 1) }));
  }
  if (draft.days) spec.closes_on = Math.floor(Date.now() / 1000) + draft.days * 86400;
  return spec;
}
