import type { Output, OutputItem } from "@app/protocol";

export interface Tile {
  key: string;
  output: Output;
  threads: { id: string; title: string }[];
  createdMs: number;
}

export function pullOf(url: string): { repo: string; number: number } | undefined {
  const m = /^https?:\/\/[^/]+\/([^/]+\/[^/]+)\/pull\/(\d+)/.exec(url);
  return m?.[1] && m[2] ? { repo: m[1].toLowerCase(), number: Number(m[2]) } : undefined;
}

export function tilesOf(all: OutputItem[]): Tile[] {
  const out: Tile[] = [];
  const byLink = new Map<string, Tile>();
  for (const it of all.toSorted((a, b) => Number(b.createdMs - a.createdMs))) {
    if (!it.output || it.output.kind === "file") continue;
    const link = it.output.kind === "pr" ? it.output.url : "";
    const same = link ? byLink.get(link) : undefined;
    const thread = { id: it.thread, title: it.threadTitle };
    if (same) {
      if (!same.threads.some((t) => t.id === thread.id)) same.threads.push(thread);
      continue;
    }
    const tile = {
      key: link || `${it.thread}:${it.output.id}`,
      output: it.output,
      threads: [thread],
      createdMs: Number(it.createdMs),
    };
    if (link) byLink.set(link, tile);
    out.push(tile);
  }
  return out;
}
