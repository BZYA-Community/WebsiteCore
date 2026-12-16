const address = /(?:https?:\/\/)?(?:www\.)?(github\.com|codeberg\.org)\/([a-z0-9][a-z0-9_.-]*)\/([a-z0-9_.-]+)/i;
const remote = /git@(github\.com|codeberg\.org):([a-z0-9][a-z0-9_.-]*)\/([a-z0-9_.-]+)/i;

/** The canonical address of the first GitHub or Codeberg repository mentioned in some pasted text. */
export function findRepository(text: string) {
  const ssh = remote.exec(text);
  const parts = ssh ?? address.exec(text);
  if (!parts) return '';
  // "evil-github.com/…" and "x.github.com/…" are other hosts.
  if (!ssh && /[a-z0-9_.@/-]/i.test(text[parts.index - 1] ?? '')) return '';
  return `https://${parts[1].toLowerCase()}/${parts[2]}/${parts[3].replace(/(?:\.git)?\.*$/i, '')}`;
}
