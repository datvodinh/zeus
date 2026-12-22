import { slugOf } from "../../lib/repos.ts";

/** What the broker's GitHub App reaches, as RepositoryList answers it. */
export type Reachable = {
  app: boolean;
  repositories: { name: string; private: boolean; takenBy: string }[];
  owners: string[];
};

export type Repository = Reachable["repositories"][number];

/** A piece of a repository's name: whether the search found it there, and whether it is the owner's part, and where it starts. */
export type Piece = { at: number; text: string; found: boolean; owner: boolean };

export type Group = { head: string; items: Repository[] };

export type Found = {
  groups: Group[];
  /** The rows that can be chosen, in the order they show. */
  free: Repository[];
  /** Each owner with how many repositories the search finds there. */
  owners: { name: string; count: number }[];
  /** "acme/web" when a GitHub address was typed or pasted. */
  link: string;
  /** The new repository on offer, its name empty until one is typed; absent when there is none to offer. */
  make?: { owner: string; name: string };
};

const ownerOf = (repo: string) => repo.slice(0, repo.indexOf("/"));
const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

/** "acme/web" for a GitHub address of it (a page, a clone address, https or ssh), else "". */
export function linkedRepository(text: string): string {
  const m = /github\.com[/:]([\w.-]+)\/([\w.-]+?)(?:\.git)?(?:[/?#].*)?$/i.exec(text.trim());
  return m ? `${m[1]}/${m[2]}` : "";
}

const wordsOf = (query: string) => {
  const link = linkedRepository(query);
  return link ? [link.toLowerCase()] : query.toLowerCase().split(/\s+/).filter(Boolean);
};

function rank(repo: string, words: string[]): number {
  const whole = words.join(" ");
  const full = repo.toLowerCase();
  const name = full.slice(full.indexOf("/") + 1);
  if (name === whole || full === whole) return 0;
  if (name.startsWith(whole)) return 1;
  return name.includes(whole) ? 2 : 3;
}

/** Finds repositories by every word typed, in any order, in owner/name; a GitHub address finds only its own. */
export function findRepositories(
  reach: Reachable,
  query: string,
  within: { owner: string; makeIn: string; has: (repo: string) => boolean },
): Found {
  const link = linkedRepository(query);
  const words = wordsOf(query);
  const hits = reach.repositories.filter((r) =>
    link ? same(r.name, link) : words.every((w) => r.name.toLowerCase().includes(w)),
  );
  const shown = hits.filter((r) => !within.owner || ownerOf(r.name) === within.owner);
  if (words.length > 0) shown.sort((a, b) => rank(a.name, words) - rank(b.name, words));
  const open = shown.filter((r) => !r.takenBy);
  const groups = (
    words.length > 0
      ? [{ head: "Matches", items: open }]
      : [
          { head: "On your computers", items: open.filter((r) => within.has(r.name)) },
          { head: "Other repositories", items: open.filter((r) => !within.has(r.name)) },
        ]
  ).filter((g) => g.items.length > 0);
  const free = groups.flatMap((g) => g.items);
  const taken = shown.filter((r) => r.takenBy);
  if (taken.length > 0) groups.push({ head: "Used by another project", items: taken });
  const names = [...new Set(reach.repositories.map((r) => ownerOf(r.name)))];
  return {
    groups,
    free,
    owners: names.map((name) => ({ name, count: hits.filter((r) => ownerOf(r.name) === name).length })),
    link,
    make: link ? undefined : toMake(reach, query, within),
  };
}

function toMake(reach: Reachable, query: string, within: { owner: string; makeIn: string }) {
  const typed = query.trim();
  const slash = typed.lastIndexOf("/");
  const asked = [typed.slice(0, Math.max(slash, 0)), within.owner];
  const owner = reach.owners.find((o) => asked.some((a) => same(a, o))) ?? within.makeIn;
  const name = slugOf(typed.slice(slash + 1));
  if (!owner || (name && existing(reach, `${owner}/${name}`))) return undefined;
  return { owner, name };
}

/** Whether the App already reaches a repository of this name, whatever its capitals. */
export const existing = (reach: Reachable, repo: string) =>
  reach.repositories.some((r) => same(r.name, repo));

/** A repository's name cut where the search found it, so what matched can be marked. */
export function piecesOf(repo: string, query: string): Piece[] {
  const found = Array.from({ length: repo.length }, () => false);
  for (const w of wordsOf(query)) {
    const at = repo.toLowerCase().lastIndexOf(w);
    if (at >= 0) found.fill(true, at, at + w.length);
  }
  const cut = repo.indexOf("/") + 1;
  const out: Piece[] = [];
  for (const [i, hit] of found.entries()) {
    const owner = i < cut;
    const last = out.at(-1);
    if (last && last.owner === owner && last.found === hit) last.text += repo.charAt(i);
    else out.push({ at: i, text: repo.charAt(i), found: hit, owner });
  }
  return out;
}
