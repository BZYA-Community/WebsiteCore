import { t } from '../locales';
import type { Asset } from '../data/config';

const resourceTypes = new Map([
  ['.pdf', 'application/pdf'],
  ['.txt', 'text/plain'],
  ['.md', 'text/plain'],
  ['.csv', 'text/csv'],
  [
    '.docx',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  ],
  [
    '.xlsx',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  ],
  [
    '.pptx',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
  ],
  ['.zip', 'application/zip'],
]);
export const handouts = [...resourceTypes.keys()].join(',');
const suffix = (name: string) =>
  name.slice(name.lastIndexOf('.')).toLowerCase();
// Windows may report CSV as Excel and Markdown as an empty type. Use the
// declared course format here. WebsiteCore still validates actual file bytes.
export function courseMime(file: Pick<Asset, 'name' | 'type'>) {
  return resourceTypes.get(suffix(file.name)) || file.type;
}
export function courseFileError(
  file: Pick<Asset, 'name' | 'size'>,
  video: boolean,
) {
  // WebsiteCore accepts configured limits up to 2 GiB. Lower deployment
  // limits are enforced by the upload ticket endpoint.
  if (file.size === 0) return t('courseEditor.chooseANonEmptyFile');
  if (file.size > 2 ** 31) return t('courseEditor.courseFileSizeLimit');
  if (
    new TextEncoder().encode(file.name).length > 255 ||
    /[\\/\r\n]/.test(file.name)
  )
    return t('courseEditor.shortenOrRenameThisFile');
  if (
    video
      ? !['.webm', '.mp4'].includes(suffix(file.name))
      : !resourceTypes.has(suffix(file.name))
  )
    return t('courseEditor.chooseFormatListedLesson');
  return '';
}
