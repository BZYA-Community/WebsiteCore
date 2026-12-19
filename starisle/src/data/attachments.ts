import {storagePrefix} from '../service/env'
import { ref, watch, type Ref } from 'vue'
import { t } from '../state'
import type { Asset } from './config'
export type FileKind = 'image' | 'video' | 'file'
export const accepted = {
  image: '.png,.jpg,.jpeg,.webp',
  video: '.mp4,.webm',
  file: '.pdf,.txt,.md,.csv,.ipynb,.docx,.xlsx,.pptx,.json,.zip',
}
export function sizeLabel(bytes: number) {
  return bytes < 1048576 ? Math.max(1, Math.ceil(bytes / 1024)) + ' KB' : (bytes / 1048576).toFixed(1) + ' MB'
}
export function validFile(file: File, kind: FileKind) {
  const ext = '.' + file.name.toLowerCase().split('.').pop()
  const formats: Record<string, string> = {
    '.jpg': 'image/jpeg',
    '.jpeg': 'image/jpeg',
    '.png': 'image/png',
    '.webp': 'image/webp',
    '.mp4': 'video/mp4',
    '.webm': 'video/webm',
  }
  if (!accepted[kind].split(',').includes(ext) || (kind !== 'file' && file.type !== formats[ext]))
    return t('请选择支持的文件类型。', 'Choose a supported file type.')
  if (!file.size) return t('文件为空。', 'The file is empty.')
  const max = { image: 12, video: 512, file: 50 }[kind]
  return file.size > max * 1048576
    ? t('请选择不超过 ' + max + ' MB 的文件。', 'Keep the file under ' + max + ' MB.')
    : ''
}
async function openStore() {
  return new Promise<IDBDatabase>((resolve, reject) => {
    const req = indexedDB.open(storagePrefix + 'preview.attachments', 1)
    req.onupgradeneeded = () => req.result.createObjectStore('files')
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
    req.onblocked = () => reject(new Error('Storage blocked'))
  })
}
async function access(id: string, value?: Blob) {
  const db = await openStore()
  try {
    return await new Promise<Blob | undefined>((resolve, reject) => {
      const tx = db.transaction('files', value ? 'readwrite' : 'readonly')
      const store = tx.objectStore('files')
      const request = value ? store.add(value, id) : store.get(id)
      tx.oncomplete = () => resolve(value ? undefined : (request.result as Blob | undefined))
      tx.onabort = () => reject(tx.error)
    })
  } finally {
    db.close()
  }
}
// Keep unsaved files in memory. Only draft, publish or profile-save commits them to this browser.
const waiting = new Map<string, File>()
export async function stage(file: File, kind: FileKind) {
  const warning = validFile(file, kind)
  if (warning) throw Error(warning)
  if (kind === 'image') {
    try {
      const bitmap = await createImageBitmap(file)
      bitmap.close()
    } catch {
      throw Error(t('无法读取图片，请更换文件。', 'This image could not be decoded.'))
    }
  }
  if (kind === 'video') {
    const clip = document.createElement('video')
    const preview = URL.createObjectURL(file)
    try {
      await new Promise<void>((resolve, reject) => {
        const invalid = () =>
          reject(
            Error(
              t(
                '此浏览器无法播放该视频，请检查文件和编码。',
                'This video cannot be played. Check its codec.',
              ),
            ),
          )
        const timer = window.setTimeout(invalid, 12000)
        clip.onloadedmetadata = () => {
          clearTimeout(timer)
          if (clip.videoWidth && Number.isFinite(clip.duration) && clip.duration > 0) resolve()
          else invalid()
        }
        clip.onerror = () => {
          clearTimeout(timer)
          invalid()
        }
        clip.preload = 'metadata'
        clip.src = preview
      })
    } finally {
      URL.revokeObjectURL(preview)
    }
  }
  const id = crypto.randomUUID()
  waiting.set(id, file)
  return { id, name: file.name, size: file.size, type: file.type } satisfies Asset
}
export async function saveFiles(assets: (Asset | undefined)[]) {
  for (const asset of assets) {
    if (!asset) continue
    const blob = waiting.get(asset.id)
    if (!blob) continue
    await access(asset.id, blob)
    waiting.delete(asset.id)
  }
}
export const abandon = (id?: string) => {
  if (id) waiting.delete(id)
}
export const readAsset = (id: string) => (waiting.has(id) ? Promise.resolve(waiting.get(id)) : access(id))
export function useAsset(source: () => string | undefined): {
  url: Ref<string>
  pending: Ref<boolean>
  missing: Ref<boolean>
} {
  const url = ref(''),
    missing = ref(false),
    pending = ref(false)
  watch(
    source,
    async (id, _, cleanup) => {
      url.value = ''
      missing.value = false
      pending.value = !!id
      if (!id) return
      let alive = true,
        owned = ''
      cleanup(() => {
        alive = false
        if (owned) URL.revokeObjectURL(owned)
      })
      try {
        const file = await readAsset(id)
        if (!alive) return
        if (file instanceof Blob) url.value = owned = URL.createObjectURL(file)
        else missing.value = true
      } catch {
        if (alive) missing.value = true
      } finally {
        if (alive) pending.value = false
      }
    },
    { immediate: true },
  )
  return { url, missing, pending }
}
