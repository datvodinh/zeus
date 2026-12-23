import { type KeyboardEvent, useCallback, useEffect, useRef, useState } from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { SearchField } from "../chrome/SearchField.tsx";
import { NoGithubApp, NoRepositories, ReposFailed } from "./NoRepositories.tsx";
import { RepoResults } from "./RepoResults.tsx";
import { findRepositories, type Made, type Reachable } from "./search.ts";

export interface NewRepository extends Made {
  chosen: boolean;
  onMake: (made: Made) => void;
}

export interface RepositoryPickerProps {
  reach: { data: unknown; error: string; reload: () => void };
  repo: string;
  onRepo: (repo: string) => void;
  fresh?: NewRepository;
  computers?: (repo: string) => string;
  usedBy: (project: string) => string;
}

const nowhere = () => "";

export function RepositoryPicker({ reach, ...p }: RepositoryPickerProps) {
  const known = reach.data as Reachable | undefined;
  if (!known && reach.error) return <ReposFailed onRetry={reach.reload} />;
  if (!known)
    return (
      <div className="bones" role="status" aria-label="Loading repositories" data-testid="repos-loading">
        {["46%", "62%", "38%", "54%"].map((width) => (
          <span key={width} className="bone" style={{ width }} />
        ))}
      </div>
    );
  if (!known.app) return <NoGithubApp />;
  if (known.repositories.length === 0 && (!p.fresh || known.owners.length === 0)) return <NoRepositories />;
  return <Picker {...p} known={known} reload={reach.reload} />;
}

function Picker({
  known,
  reload,
  repo,
  onRepo,
  fresh,
  computers = nowhere,
  usedBy,
}: Omit<RepositoryPickerProps, "reach"> & { known: Reachable; reload: () => void }) {
  const wide = useWideWindow();
  const [query, setQuery] = useState("");
  const [at, setAt] = useState(-1);
  const found = findRepositories(known, query, (name) => computers(name) !== "", fresh?.name);
  const all = found.make.length + found.free.length;
  const on = Math.min(at, all - 1);
  const leave = useReloadOnReturn(reload);
  const take = (i: number) => {
    const made = found.make[i];
    const old = found.free[i - found.make.length];
    if (made) fresh?.onMake(made);
    else if (old) onRepo(old.name);
  };
  const key = (e: KeyboardEvent) => {
    if (e.nativeEvent.isComposing) return;
    const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
    if (step) setAt(Math.max(0, Math.min(on + step, all - 1)));
    else if (e.key === "Enter") take(Math.max(on, query && found.free.length > 0 ? found.make.length : 0));
    else return;
    e.preventDefault();
  };
  return (
    <div className="repos" data-testid="repository">
      <SearchField
        value={query}
        onChange={(v) => {
          setQuery(v);
          setAt(-1);
        }}
        onKeyDown={key}
        placeholder="Search, or paste a GitHub link"
        autoFocus={wide}
        testId="repo-search"
      />
      <RepoResults
        found={found}
        query={query}
        repo={repo}
        fresh={fresh}
        at={wide ? on : -1}
        computers={computers}
        usedBy={usedBy}
        onRepo={onRepo}
        onLeave={leave}
      />
    </div>
  );
}

function useReloadOnReturn(reload: () => void): () => void {
  const away = useRef(false);
  useEffect(() => {
    const back = () => {
      if (!away.current) return;
      away.current = false;
      reload();
    };
    window.addEventListener("focus", back);
    return () => window.removeEventListener("focus", back);
  }, [reload]);
  return useCallback(() => {
    away.current = true;
  }, []);
}
