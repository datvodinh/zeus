import { slugOf } from "../../lib/repos.ts";

export type Reachable = {
  app: boolean;
  repositories: { name: string; private: boolean; takenBy: string }[];
  owners: string[];
};

export type Repository = Reachable["repositories"][number];

export type Piece = { at: number; text: string; found: boolean; owner: boolean };

export type Group = { head: string; items: Repository[] };

export type Made = { owner: string; name: string };

export type Found = {
  groups: Group[];
  free: Repository[];
  link: string;
  make: Made[];
};

const ownerOf = (repo: string) => repo.slice(0, repo.indexOf("/"));
const same = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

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

export function findRepositories(
  reach: Reachable,
  query: string,
  has: (repo: string) => boolean,
  called?: string,
): Found {
  const link = linkedRepository(query);
  const words = wordsOf(query);
  const shown = reach.repositories.filter((r) =>
    link ? same(r.name, link) : words.every((w) => r.name.toLowerCase().includes(w)),
  );
  if (words.length > 0) shown.sort((a, b) => rank(a.name, words) - rank(b.name, words));
  const open = shown.filter((r) => !r.takenBy);
  const near = open.filter((r) => has(r.name));
  const far = open.filter((r) => !has(r.name));
  const groups = (
    words.length > 0
      ? [{ head: "", items: open }]
      : [
          { head: "On your machines", items: near },
          { head: near.length > 0 ? "Others" : "Your repositories", items: far },
        ]
  ).filter((g) => g.items.length > 0);
  const free = groups.flatMap((g) => g.items);
  const taken = shown.filter((r) => r.takenBy);
  if (taken.length > 0) groups.push({ head: "Used by another project", items: taken });
  return { groups, free, link, make: link || called === undefined ? [] : toMake(reach, query, called) };
}

function toMake(reach: Reachable, query: string, called: string): Made[] {
  const typed = query.trim();
  const slash = typed.lastIndexOf("/");
  const asked = typed.slice(0, Math.max(slash, 0));
  const name = slugOf(typed.slice(slash + 1)) || called;
  return reach.owners
    .filter((o) => !asked || same(o, asked))
    .map((owner) => ({ owner, name }))
    .filter((m) => !m.name || !existing(reach, `${m.owner}/${m.name}`));
}

export const existing = (reach: Reachable, repo: string) =>
  reach.repositories.some((r) => same(r.name, repo));

export function piecesOf(repo: string, query: string): Piece[] {
  const found = Array.from({ length: repo.length }, () => false);
  for (const w of wordsOf(query)) {
    const at = repo.toLowerCase().lastIndexOf(w);
    if (at >= 0) found.fill(true, at, at + w.length);
  }
  const cut = ownerOf(repo).length + 1;
  const out: Piece[] = [];
  for (const [i, hit] of found.entries()) {
    const owner = i < cut;
    const last = out.at(-1);
    if (last && last.owner === owner && last.found === hit) last.text += repo.charAt(i);
    else out.push({ at: i, text: repo.charAt(i), found: hit, owner });
  }
  return out;
}
