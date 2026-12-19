import { type WorkDraft, type StoryDraft, type StoryAsset } from '../store';
import { t } from '../locales';
import { readAsset } from '../data/attachments';
import { api, ApiError, can } from './client';
const invalid = (msg: string) => new ApiError(msg, 0, 400);
export async function submitPublication(
  draft: WorkDraft | StoryDraft,
  body: string,
  summary: string,
  assets: StoryAsset[],
  github: string,
  external: string,
) {
  const isWork = 'type' in draft;
  const tags = (draft.tags || []).filter(Boolean);
  const title = draft.title.trim();
  if (
    !can(...(isWork ? ['post.create', 'content.upload'] : ['column.publish']))
  )
    throw invalid(t('writer.publishingNotAvailableAccount'));
  if (assets.length && !can('content.upload'))
    throw invalid(t('writer.youDoNotHaveUploadPermissions'));
  const limit = isWork ? 6 : 32;
  if (assets.some((a) => a.kind !== 'image') || assets.length > limit) {
    throw invalid(
      t('writer.reviewSupportsUpLimitImagesRemoveVideo', { limit }),
    );
  }
  // Keep the reviewed image order separate from Markdown. Never store a local
  // IndexedDB key or approve a remote image substituted after moderation.
  let copy = body;
  const slots = new Map(assets.map((a, i) => [a.slot, i + 1]));
  const reference = /!\[([^\]]*)\]\(#asset-(\d+)\)/g;
  // Article slots are 1-based positions in the reviewed attachment array,
  // never URLs supplied by the author. Existing project galleries keep captions.
  copy = copy.replace(reference, (_, alt, slot) => {
    const n = slots.get(Number(slot));
    if (!n) throw invalid(t('writer.reinsertTheMissingImage'));
    return isWork
      ? t('writer.figureIndex', { index: n })
      : '![' + alt + '](#asset-' + n + ')';
  });
  if (
    /!\[[^\]]*\]\s*\(|<(img|video|iframe)\b/i.test(copy.replace(reference, ''))
  )
    throw invalid(t('writer.insertLocalImageRemoteImagesCannotBe'));
  if (isWork && draft.summary?.trim() && draft.summary.trim() !== copy)
    copy = [draft.summary.trim(), copy].filter(Boolean).join('\n\n');
  const url = isWork
    ? draft.type === 'paper'
      ? external || github
      : github
    : '';
  if (external && external !== url) copy += '\n\n' + external;
  if (github && github !== url) copy += '\n\n' + github;
  if (isWork && !copy.trim() && !url)
    throw invalid(t('writer.addADescriptionOrLink'));
  if (isWork && Array.from(copy).length > 30000)
    throw invalid(t('writer.useUpTo30000Characters'));
  const images: string[] = [];
  for (const asset of assets) {
    const file = await readAsset(asset.id);
    if (!file) throw invalid(t('writer.reattachTheImageToYourDraft'));
    const form = new FormData();
    form.append('type', 'public/image');
    form.append('file', file, asset.name);
    const out = await api<{ content: string }>('attachment', form);
    if (!out.content) throw invalid(t('writer.couldNotUploadTheImage'));
    images.push(out.content);
  }
  if (isWork) {
    await api('project', {
      kind: draft.type,
      subject: draft.subject || 0,
      title,
      images,
      tags,
      url,
      intro: copy.trim(),
      creator_role: draft.creatorRole || 'first',
      invites: (draft.invites || []).map(({ user_id, role }) => ({
        user_id,
        role,
      })),
    });
  } else {
    await api('column/submit', {
      kind: 'article',
      category: draft.category,
      title,
      summary,
      body: copy,
      tags,
      // WebsiteCore reserves cover for collections. Article previews use the first reviewed image.
      attachments: images.map((content, i) => ({
        content,
        type: 3,
        sort: i + 1,
      })),
    });
  }
}
