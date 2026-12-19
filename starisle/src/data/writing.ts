import { computed, ref, shallowRef, nextTick, type Ref } from 'vue'
import { t, words as w, notify, type StoryAsset } from '../state'

export const maxCopy = 80000
export const maxTags = 5
export const maxTagLength = 24
export const toolGroups = [
  [
    ['undo', 'arrow-u-up-left', w('撤销', 'Undo')],
    ['redo', 'arrow-u-up-right', w('重做', 'Redo')],
    ['clear', 'eraser', w('清格式', 'Clear')],
  ],
  [
    ['heading', 'text-h', w('标题', 'Heading')],
    ['bold', 'text-b', w('加粗', 'Bold')],
    ['italic', 'text-italic', w('斜体', 'Italic')],
    ['strike', 'text-strikethrough', w('删除线', 'Strike')],
  ],
  [
    ['bullet', 'list-bullets', w('列表', 'List')],
    ['number', 'list-numbers', w('编号', 'Number')],
    ['quote', 'quotes', w('引用', 'Quote')],
    ['rule', 'minus', w('分割线', 'Divider')],
    ['code', 'code-block', w('代码块', 'Code')],
  ],
  [
    ['image', 'image-square', w('图片', 'Image')],
    ['video', 'video-camera', w('视频', 'Video')],
    ['link', 'link', w('链接', 'Link')],
    ['math', 'sigma', w('公式', 'Math')],
    ['table', 'table', w('表格', 'Table')],
    ['file', 'paperclip', w('附件', 'Attach')],
  ],
  [
    ['import', 'file-arrow-up', w('导入', 'Import')],
    ['export', 'file-arrow-down', w('导出', 'Export')],
  ],
] as const

// Keep media insertion in the first viewport of the narrow project toolbar.
const mediaKeys = new Set(['image', 'video', 'file', 'link'])
export const mobileWorkTools = [
  toolGroups[3].filter(([key]) => mediaKeys.has(key)),
  toolGroups[1],
  toolGroups[2],
  toolGroups[3].filter(([key]) => !mediaKeys.has(key)),
  toolGroups[0],
  toolGroups[4],
]

type Frame = { text: string; start: number; end: number }
const fence = '\x60\x60\x60'
export function format(frame: Frame, command: string): Frame {
  const { text, start: a, end: b } = frame
  const selected = text.slice(a, b)
  const pre = text.slice(0, a)
  const post = text.slice(b)
  function swap(i: number, j: number, result: string, start = i, end = start + result.length): Frame {
    return { text: text.slice(0, i) + result + text.slice(j), start, end }
  }
  function wrap(before: string, after: string, sample: string) {
    if (selected && pre.endsWith(before) && post.startsWith(after))
      return swap(a - before.length, b + after.length, selected)
    if (
      selected.startsWith(before) &&
      selected.endsWith(after) &&
      selected.length >= before.length + after.length
    )
      return swap(a, b, selected.slice(before.length, -after.length))
    const inner = selected || sample
    return swap(a, b, before + inner + after, a + before.length, a + before.length + inner.length)
  }
  function block(content: string, sample = '', offset = 0) {
    const before = pre && !pre.endsWith('\n\n') ? (pre.endsWith('\n') ? '\n' : '\n\n') : ''
    const after = post && !post.startsWith('\n') ? '\n\n' : '\n'
    const start = a + before.length + (sample ? offset : content.length + after.length)
    return swap(a, b, before + content + after, start, start + sample.length)
  }
  if (command === 'bold') return wrap('**', '**', t('加粗文字', 'Bold text'))
  if (command === 'italic') return wrap('*', '*', t('斜体文字', 'Italic text'))
  if (command === 'strike') return wrap('~~', '~~', t('删除文字', 'Strikethrough'))
  if (command === 'math') return wrap('$', '$', 'E = mc^2')
  if (command === 'link') {
    const url = selected.match(/^https:\/\/\S+$/i)?.[0]
    const caption = url ? t('链接文字', 'Link text') : selected || t('链接文字', 'Link text')
    const start = a + (url ? 1 : caption.length + 3)
    return swap(
      a,
      b,
      '[' + caption + '](' + (url || 'https://') + ')',
      start,
      start + (url ? caption.length : 8),
    )
  }
  if (command === 'code') {
    const sample = selected || t('在这里输入代码', 'Your code')
    return block(fence + '\n' + sample + '\n' + fence, sample, fence.length + 1)
  }
  if (command === 'table') {
    const label = t('指标', 'Metric')
    return block(
      '| ' +
        label +
        ' | ' +
        t('结果', 'Result') +
        ' |\n| --- | --- |\n| ' +
        (selected || 'A') +
        ' | 1 |\n| B | 2 |',
      label,
      2,
    )
  }
  if (command === 'rule') return block((selected ? selected + '\n\n' : '') + '---')
  const start = pre.lastIndexOf('\n') + 1
  const finish = text.indexOf('\n', b > 0 && b > a && text[b - 1] === '\n' ? b - 1 : b)
  const end = finish >= 0 ? finish : text.length
  if (command === 'clear') {
    const source = selected || text.slice(start, end)
    const cleaned = source
      .replace(/^(?:#{1,6}\s+|>\s?|[-*+]\s+|\d+\.\s+|\x60{3}\w*$)/gm, '')
      .replace(/(\*\*|__|~~|\x60|\*)(.+?)\1/g, '$2')
      .replace(/(?<!!)\[([^\]]+)\]\(https:\/\/[^)]+\)/g, '$1')
    return swap(selected ? a : start, selected ? b : end, cleaned)
  }
  // Apply block commands to complete lines and toggle repeated format commands off.
  const lines = text.slice(start, end).split('\n')
  const patterns: Record<string, RegExp> = {
    heading: /^#{1,6} +/,
    number: /^\d+\. +/,
    bullet: /^[-*+] +/,
    quote: /^> ?/,
  }
  const pattern = patterns[command]
  if (!pattern) return frame
  const remove = lines.every((line) => pattern.test(line))
  const copy = lines
    .map((line, i) => {
      const marker =
        command === 'heading'
          ? '## '
          : command === 'quote'
            ? '> '
            : command === 'number'
              ? String(i + 1) + '. '
              : '- '
      const plain = line.replace(pattern, '')
      return (remove ? '' : marker) + plain
    })
    .join('\n')
  return a === b ? swap(start, end, copy, start + copy.length, start + copy.length) : swap(start, end, copy)
}

export function useWriting(body: Ref<string>, input: Ref<HTMLTextAreaElement | undefined>) {
  const past = shallowRef<Frame[]>([]),
    future = shallowRef<Frame[]>([])
  const canUndo = computed(() => past.value.length > 0)
  const canRedo = computed(() => future.value.length > 0)
  const composing = ref(false)
  let lastTyping = 0
  const current = (): Frame => ({
    text: body.value,
    start: input.value?.selectionStart || 0,
    end: input.value?.selectionEnd || 0,
  })
  const stash = (frame: Frame) => {
    past.value = [...past.value.slice(-39), frame]
    future.value = []
  }
  function beforeInput(ev: InputEvent) {
    if (composing.value || ev.isComposing) return
    if (ev.inputType === 'historyUndo' || ev.inputType === 'historyRedo') {
      ev.preventDefault()
      apply(ev.inputType === 'historyUndo' ? 'undo' : 'redo')
      return
    }
    const now = Date.now()
    if (!lastTyping || now - lastTyping > 750 || ev.inputType !== 'insertText') stash(current())
    lastTyping = ev.inputType === 'insertText' ? now : 0
  }
  function composition(active: boolean) {
    composing.value = active
    if (active) {
      stash(current())
      lastTyping = 0
    }
  }
  function sync() {
    if (input.value) body.value = input.value.value
  }
  function select(start: number, end = start) {
    nextTick(() => {
      const el = input.value
      if (!el) return
      el.focus({ preventScroll: true })
      el.setSelectionRange(start, end)
      // Scroll only the editor so the toolbar stays in reach.
      const mirror = document.createElement('div')
      const styles = getComputedStyle(el)
      mirror.style.cssText =
        'position:fixed;top:0;left:0;pointer-events:none;visibility:hidden;white-space:pre-wrap;overflow-wrap:anywhere;'
      mirror.style.width = el.clientWidth + 'px'
      mirror.style.font = styles.font
      mirror.style.lineHeight = styles.lineHeight
      mirror.style.padding = styles.padding
      mirror.textContent = el.value.slice(0, start) + '\u200b'
      document.body.appendChild(mirror)
      const y = mirror.clientHeight - parseFloat(styles.paddingBottom)
      mirror.remove()
      const box = el.closest('.paper-scroll')
      if (box instanceof HTMLElement) {
        const top = el.getBoundingClientRect().top - box.getBoundingClientRect().top + y
        if (top < 38 || top > box.clientHeight - 25) box.scrollTop += top - box.clientHeight * 0.35
      }
    })
  }
  function restore(frame: Frame) {
    lastTyping = 0
    body.value = frame.text
    select(frame.start, frame.end)
  }
  function replace(result: Frame) {
    if (result.text.length > maxCopy) {
      notify(t('正文最多 8 万字符。', 'Limit the story to 80,000 characters.'))
      return false
    }
    const prior = current()
    if (result.text !== prior.text) stash(prior)
    restore(result)
    return true
  }
  function insert(value: string) {
    const { text, start, end } = current()
    const offset = start + value.length
    return replace({ text: text.slice(0, start) + value + text.slice(end), start: offset, end: offset })
  }
  function insertAssets(assets: StoryAsset[]) {
    const { text, start, end } = current()
    const before = text.slice(0, start)
    const after = text.slice(end)
    const lead = !before || before.endsWith('\n\n') ? '' : before.endsWith('\n') ? '\n' : '\n\n'
    const tail = after.startsWith('\n\n') ? '' : after.startsWith('\n') ? '\n' : '\n\n'
    const refs = assets.map(({ name, slot }) => {
      const label = name.replace(/[\[\]\\\r\n]/g, ' ').slice(0, 96)
      return '![' + label + '](#asset-' + slot + ')'
    })
    return insert(lead + refs.join('\n\n') + tail)
  }
  function apply(command: string) {
    if (command === 'undo' || command === 'redo') {
      const from = command === 'undo' ? past : future,
        to = command === 'undo' ? future : past
      if (!from.value.length) return
      const frame = from.value.at(-1)!
      from.value = from.value.slice(0, -1)
      to.value = [...to.value, current()]
      restore(frame)
    } else replace(format(current(), command))
  }
  function shortcut(ev: KeyboardEvent) {
    if (ev.isComposing || (!ev.ctrlKey && !ev.metaKey)) return
    const commands: Record<string, string> = {
      z: ev.shiftKey ? 'redo' : 'undo',
      y: 'redo',
      b: 'bold',
      i: 'italic',
      k: 'link',
    }
    const command = commands[ev.key.toLowerCase()]
    if (command) {
      ev.preventDefault()
      apply(command)
    }
  }
  return { canUndo, canRedo, apply, beforeInput, sync, composition, insert, insertAssets, select, shortcut }
}

export function outline(body: string) {
  const points: { title: string; position: number; level: number }[] = []
  let position = 0,
    marker = ''
  for (const line of body.split('\n')) {
    const delim = line.match(/^ {0,3}(\x60{3,}|~{3,})/)?.[1]
    if (delim && !marker) marker = delim
    else if (delim?.startsWith(marker) && marker) marker = ''
    const title = line.match(/^ {0,3}(#{1,6})\s+(.+?)\s*#*\s*$/)
    if (!marker && title) points.push({ title: title[2], level: title[1].length, position })
    position += line.length + 1
  }
  return points
}
