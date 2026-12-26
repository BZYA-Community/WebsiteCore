export interface GitHubRepository {
  owner: string;
  name: string;
  url: string;
}

export type ProjectRepository = GitHubRepository & { provider: 'github' | 'codeberg' };

const repositoryURL = /^(?:https?:\/\/)?(?:www\.)?github\.com\/([a-z0-9]+(?:-[a-z0-9]+)*)\/([a-z0-9_.-]+)\/?$/i;
const codebergRepositoryURL = /^https:\/\/codeberg\.org\/([a-z0-9][a-z0-9_.-]{0,99})\/([a-z0-9_.-]+)\/?$/i;

function repositoryName(value: string) {
  const name = value.replace(/\.git$/i, '');
  return !name || name === '.' || name === '..' || name.length > 100 || /\.git$/i.test(name) ? undefined : name;
}

export function parseGitHubRepository(value: string): GitHubRepository | undefined {
  const input = value.trim();
  if (input.length > 170) return;
  const parts = repositoryURL.exec(input);
  if (!parts || parts[1].length > 39) return;
  const owner = parts[1];
  const name = repositoryName(parts[2]);
  if (!name) return;
  return { owner, name, url: `https://github.com/${owner}/${name}` };
}

export function parseProjectRepository(value: string): ProjectRepository | undefined {
  const github = parseGitHubRepository(value);
  if (github) return { ...github, provider: 'github' };
  const input = value.trim();
  if (input.length > 230) return;
  const parts = codebergRepositoryURL.exec(input);
  if (!parts) return;
  const owner = parts[1];
  const name = repositoryName(parts[2]);
  if (name) return { owner, name, provider: 'codeberg', url: `https://codeberg.org/${owner}/${name}` };
}
