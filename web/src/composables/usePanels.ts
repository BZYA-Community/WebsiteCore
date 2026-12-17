import { reactive, type InjectionKey, type Ref } from 'vue';
import { getPanelStates, type PanelState } from '@/api/community';

export { PANEL_CONTENT, panelOf, panelWords, parsePanel } from '@/utils/panel';

/** Live states by post, shared by every card that shows the same post. */
export const panelStates = reactive(new Map<number, PanelState>());
export function keepStates(items: PanelState[] | undefined) {
  for (const item of items ?? []) panelStates.set(item.post_id, item);
}

// Cards ask one by one while a list renders; they are answered together.
const wanted = new Set<number>();
let timer: ReturnType<typeof setTimeout> | undefined;
export function wantPanel(id: number, fresh = false) {
  if (!(id > 0) || (!fresh && panelStates.has(id))) return;
  wanted.add(id);
  timer ??= setTimeout(() => {
    timer = undefined;
    const ids = [...wanted];
    wanted.clear();
    for (let i = 0; i < ids.length; i += 50) getPanelStates(ids.slice(i, i + 50)).then((res) => keepStates(res.items)).catch(() => {});
  }, 24);
}

/** Lets a comment offer itself as the answer to the question it stands under. */
export interface QuestionContext { answerId: Ref<number>; canAccept: Ref<boolean>; accept: (commentId: number) => Promise<void> }
export const questionKey: InjectionKey<QuestionContext> = Symbol('question');
