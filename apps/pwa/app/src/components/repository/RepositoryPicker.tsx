import { Icon } from "@app/ui";
import { useCallback, useEffect, useId, useRef, useState } from "react";
import { useWideWindow } from "../../hooks/useWide.ts";
import { NoGithubApp, NoRepositories, ReposFailed } from "./NoRepositories.tsx";
import { RepoMark, RepoName } from "./RepoName.tsx";
import { RepoPage } from "./RepoPage.tsx";
import { RepoResults } from "./RepoResults.tsx";
import type { Reachable } from "./search.ts";
import { useRepoSearch } from "./useRepoSearch.ts";

/** A new repository to make: where, and its name as typed. */
export type NewRepository = {
  owner: string;
  name: string;
  /** Another name or owner typed in the field. */
  onChange: (next: { owner?: string; name?: string }) => void;
  /** The row that makes one: `name` is empty when nothing was typed. */
  onMake: (owner: string, name: string) => void;
  /** Whether it is what is chosen, rather than `repo`. */
  chosen: boolean;
};

export type RepositoryPickerProps = {
  /** repository.list as the hook loads it. */
  reach: { data: unknown; error: string; reload: () => void };
  /** The repository chosen, "" for none. */
  repo: string;
  onRepo: (repo: string) => void;
  /** Absent where one can't be made, as for a project from before. */
  fresh?: NewRepository;
  computers?: (repo: string) => string;
  usedBy: (project: string) => string;
  /** The line under the field. */
  hint?: string;
  /** The hint says what is wrong. */
  wrong?: boolean;
  /** Start in the search with its panel open. */
  start?: boolean;
};

const nowhere = () => "";
const none: Reachable = { app: true, repositories: [], owners: [] };

/** Chooses a project's one GitHub repository: a search over what the broker's GitHub App reaches, or a new private
 * one, folded to a line once there is one. */
export function RepositoryPicker(p: RepositoryPickerProps) {
  const reach = p.reach.data as Reachable | undefined;
  if (!reach && p.reach.error) return <ReposFailed onRetry={p.reach.reload} />;
  if (reach && !reach.app) return <NoGithubApp />;
  if (reach?.repositories.length === 0 && (!p.fresh || reach.owners.length === 0)) return <NoRepositories />;
  return <Picker {...p} loaded={reach !== undefined} known={reach ?? none} />;
}

function Picker({
  loaded,
  known,
  reach,
  repo,
  onRepo,
  fresh,
  computers = nowhere,
  usedBy,
  hint,
  wrong,
  start = false,
}: RepositoryPickerProps & { loaded: boolean; known: Reachable }) {
  const wide = useWideWindow();
  const listId = useId();
  const [open, setOpen] = useState(start && wide);
  const [picked, setPicked] = useState(false);
  const change = useRef<HTMLButtonElement>(null);
  const root = useRef<HTMLDivElement>(null);
  const onLeave = useReloadOnReturn(reach.reload);
  const fold = () => {
    search.setQuery("");
    setOpen(false);
    setPicked(true);
  };
  const choose = (name: string) => {
    onRepo(name);
    fold();
  };
  const make = (owner: string, name: string) => {
    fresh?.onMake(owner, name);
    fold();
  };
  const search = useRepoSearch({
    reach: fresh ? known : { ...known, owners: [] },
    makeIn: fresh?.owner ?? "",
    has: (name) => computers(name) !== "",
    open,
    setOpen,
    onRepo: choose,
    onMake: make,
  });
  // The search field is gone once you choose: the keyboard goes on from what took its place.
  useEffect(() => {
    if (picked && !open) change.current?.focus();
    setPicked(false);
  }, [picked, open]);
  const reopen = () => {
    search.setQuery("");
    setOpen(true);
  };
  const making = !!fresh?.chosen;
  const chosen = known.repositories.find((r) => r.name === repo);
  const searching = wide ? open || (!repo && !making) : !repo && !making;
  const results = (
    <RepoResults
      search={search}
      loaded={loaded}
      listId={listId}
      computers={computers}
      usedBy={usedBy}
      onRepo={choose}
      onMake={fresh && make}
      onLeave={onLeave}
      keyed={wide}
    />
  );
  const changeButton = (
    <button type="button" className="rpchange" ref={change} onClick={reopen} data-testid="repo-change">
      Change
    </button>
  );
  return (
    <div
      className="rpick"
      ref={root}
      data-testid="repository"
      onBlur={(e) => wide && open && !root.current?.contains(e.relatedTarget) && setOpen(false)}
    >
      {searching && !wide && (
        <button type="button" className="rpfield" onClick={reopen} data-testid="repo-open">
          <Icon name="search" size="s" />
          <span className="l2">Choose a repository</span>
        </button>
      )}
      {searching && wide && (
        <div className="rpfield edit">
          <Icon name="search" size="s" />
          <input
            role="combobox"
            aria-label="Repository"
            aria-expanded={open}
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={open && loaded ? `${listId}-${search.active}` : undefined}
            autoComplete="off"
            spellCheck={false}
            placeholder="Search, or paste a GitHub link"
            value={search.query}
            onChange={(e) => {
              search.setQuery(e.target.value);
              setOpen(true);
            }}
            onFocus={() => setOpen(true)}
            onClick={() => setOpen(true)}
            onKeyDown={search.onKey}
            autoFocus={open}
            data-testid="repo-search"
          />
        </div>
      )}
      {!searching && !making && (
        <div className="rpfield" data-testid="repo-chosen">
          {chosen && <RepoMark secret={chosen.private} />}
          <RepoName repo={repo} />
          {changeButton}
        </div>
      )}
      {!searching && fresh?.chosen && (
        <div className="rpfield edit" data-testid="repo-new">
          <Icon name="plus" size="s" />
          {known.owners.length > 1 ? (
            <select
              aria-label="Owner"
              value={fresh.owner}
              onChange={(e) => fresh.onChange({ owner: e.target.value })}
            >
              {known.owners.map((o) => (
                <option key={o}>{o}</option>
              ))}
            </select>
          ) : (
            <span className="l2">{fresh.owner}</span>
          )}
          <span className="l2">/</span>
          <input
            aria-label="Repository name"
            placeholder="name"
            autoComplete="off"
            spellCheck={false}
            value={fresh.name}
            onChange={(e) => fresh.onChange({ name: e.target.value.replaceAll(/\s+/g, "-") })}
            data-testid="repo-new-name"
          />
          {changeButton}
        </div>
      )}
      {hint && (
        <p className={wrong ? "rphint err" : "rphint"} aria-live="polite" data-testid="repo-hint">
          {hint}
        </p>
      )}
      {open && wide && (
        // A press in the panel leaves the caret in the search, so the list is still there for the click.
        <div className="rppanel" role="presentation" onMouseDown={(e) => e.preventDefault()}>
          {results}
        </div>
      )}
      {open && !wide && (
        <RepoPage search={search} onClose={() => setOpen(false)}>
          {results}
        </RepoPage>
      )}
    </div>
  );
}

/** Reads the list again when the window is back from GitHub, where the App may have been given one more. */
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
