import { type KeyboardEvent, useState } from "react";
import { type Found, findRepositories, type Reachable } from "./search.ts";

/** What a person gave the search: the words, the owner it is kept to, and the row the arrow keys are on. */
export interface RepoSearch {
  query: string;
  setQuery: (q: string) => void;
  owner: string;
  setOwner: (o: string) => void;
  found: Found;
  /** The row Return takes: an index into `found.free`, and one past its end for the new repository. */
  active: number;
  setActive: (i: number) => void;
  onKey: (e: KeyboardEvent) => void;
}

export function useRepoSearch({
  reach,
  makeIn,
  has,
  open,
  setOpen,
  onRepo,
  onMake,
}: {
  reach: Reachable;
  makeIn: string;
  has: (repo: string) => boolean;
  open: boolean;
  setOpen: (open: boolean) => void;
  onRepo: (repo: string) => void;
  onMake: (owner: string, name: string) => void;
}): RepoSearch {
  const [query, setWords] = useState("");
  const [owner, setIn] = useState("");
  const [at, setActive] = useState(0);
  const found = findRepositories(reach, query, { owner, makeIn, has });
  const last = found.make ? found.free.length : found.free.length - 1;
  const active = Math.max(0, Math.min(at, last));
  const setQuery = (q: string) => {
    setWords(q);
    setActive(0);
  };
  const take = () => {
    const repo = found.free[active];
    if (repo) onRepo(repo.name);
    else if (found.make) onMake(found.make.owner, found.make.name);
  };
  const keys: Record<string, () => void> = {
    ArrowDown: () => (open ? setActive(Math.min(active + 1, last)) : setOpen(true)),
    ArrowUp: () => setActive(Math.max(active - 1, 0)),
    Enter: () => (open ? take() : setOpen(true)),
    Escape: () => (query ? setQuery("") : setOpen(false)),
  };
  return {
    query,
    setQuery,
    owner,
    setOwner: (o) => {
      setIn(o);
      setActive(0);
    },
    found,
    active,
    setActive,
    onKey: (e) => {
      const act = keys[e.key];
      // Escape with nothing open is the dialog's.
      if (!act || e.nativeEvent.isComposing || (e.key === "Escape" && !open)) return;
      e.preventDefault();
      e.stopPropagation();
      act();
    },
  };
}
