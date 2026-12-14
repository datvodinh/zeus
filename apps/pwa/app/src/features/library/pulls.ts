import type { Output } from "@app/protocol";

/** An output in the list, with the thread that recorded it. */
export interface Item {
  output: Output;
  thread: string;
  threadTitle: string;
  createdMs: number;
  project: string;
}

/** A tile: one output, or one pull request with every thread that recorded it. */
export interface Tile {
  key: string;
  first: Item;
  threads: { id: string; title: string }[];
  createdMs: number;
}

/** The pull request a GitHub link names: owner/repo and its number. */
export function pullOf(url: string): { repo: string; number: number } | undefined {
  const m = /^https?:\/\/[^/]+\/([^/]+\/[^/]+)\/pull\/(\d+)/.exec(url);
  return m?.[1] && m[2] ? { repo: m[1].toLowerCase(), number: Number(m[2]) } : undefined;
}

/** Tiles newest first; a pull request several threads recorded is one tile, merged by its link. */
export function tilesOf(items: Item[]): Tile[] {
  const out: Tile[] = [];
  const byLink = new Map<string, Tile>();
  for (const it of items.toSorted((a, b) => b.createdMs - a.createdMs)) {
    const link = it.output.kind === "pr" && it.output.url ? it.output.url : "";
    const same = link ? byLink.get(link) : undefined;
    if (same) {
      if (!same.threads.some((t) => t.id === it.thread))
        same.threads.push({ id: it.thread, title: it.threadTitle });
      continue;
    }
    const tile = {
      key: link || `${it.thread}:${it.output.id}`,
      first: it,
      threads: [{ id: it.thread, title: it.threadTitle }],
      createdMs: it.createdMs,
    };
    if (link) byLink.set(link, tile);
    out.push(tile);
  }
  return out;
}
