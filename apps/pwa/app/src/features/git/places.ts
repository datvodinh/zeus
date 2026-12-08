import type { Target } from "./useChange.ts";

/** Where a change's pages are: base is the chat or thread it was opened from. */
export interface Place {
  base: string;
  target: Target;
  /** The stream of that chat or thread. */
  stream: string;
}

export function page(p: Place): string {
  return p.target.kind === "pull" ? `${p.base}/pr/${p.target.repo}/${p.target.number}` : `${p.base}/changes`;
}

export const filePage = (p: Place, path: string) => `${page(p)}/files/${encodeURIComponent(path)}`;
