export interface GitHubRepository {
  owner: string;
  name: string;
  url: string;
}

const repositoryURL = /^(?:https?:\/\/)?(?:www\.)?github\.com\/([a-z0-9]+(?:-[a-z0-9]+)*)\/([a-z0-9_.-]+)\/?$/i;

export function parseGitHubRepository(value: string): GitHubRepository | undefined {
  const input = value.trim();
  if (input.length > 170) return;
  const parts = repositoryURL.exec(input);
  if (!parts || parts[1].length > 39) return;
  const owner = parts[1];
  const name = parts[2].replace(/\.git$/i, '');
  if (!name || name === '.' || name === '..' || name.length > 100 || /\.git$/i.test(name)) return;
  return { owner, name, url: `https://github.com/${owner}/${name}` };
}
