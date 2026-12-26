import type { Favourite, Project, ProjectCommand } from './types';

export interface SearchItem {
  kind: 'command' | 'project';
  project: string;
  /** Empty for a project. */
  command: string;
  description: string;
}

const MAX_RESULTS = 50;

/** Lower is better; Infinity when word does not match. */
function rank(word: string, item: SearchItem, aliases: string[]): number {
  const names = [item.kind === 'command' ? item.command : item.project, ...aliases].map((n) => n.toLowerCase());
  if (names.includes(word)) return 0;
  if (names.some((n) => n.startsWith(word))) return 1;
  if (names.some((n) => n.includes(word))) return 2;
  if (item.project.toLowerCase().includes(word)) return 3;
  return item.description.toLowerCase().includes(word) ? 4 : Infinity;
}

/**
 * Finds projects and commands that match every word of query, best first.
 * Among equals favourites win. Without a query everything matches.
 */
export function search(query: string, projects: Project[], commands: ProjectCommand[], favourites: Favourite[]): SearchItem[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  const isFavourite = (i: SearchItem) => favourites.some((f) => f.project === i.project && f.command === i.command);
  const candidates = [
    ...projects.map((p) => ({ item: { kind: 'project', project: p.name, command: '', description: '' } as SearchItem, aliases: [] as string[] })),
    ...commands.map((c) => ({
      item: { kind: 'command', project: c.project, command: c.name, description: c.description ?? '' } as SearchItem,
      aliases: c.aliases,
    })),
  ];
  return candidates
    .map(({ item, aliases }) => ({
      item,
      score: words.reduce((sum, w) => sum + rank(w, item, aliases), 0),
      favourite: isFavourite(item) ? 0 : 1,
    }))
    .filter((c) => c.score < Infinity)
    .sort((a, b) => a.score - b.score || a.favourite - b.favourite) // stable: keeps the given order
    .slice(0, MAX_RESULTS)
    .map((c) => c.item);
}
