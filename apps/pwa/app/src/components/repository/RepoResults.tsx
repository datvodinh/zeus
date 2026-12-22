import { Icon } from "@app/ui";
import { useEffect, useRef } from "react";
import { RepoMark, RepoName } from "./RepoName.tsx";
import type { Repository } from "./search.ts";
import { useGithubApp } from "./useGithubApp.ts";
import type { RepoSearch } from "./useRepoSearch.ts";

/** What a search finds: owners to keep to, the repositories in groups, and a new one to make. The search panel on
 * the desk and the Repository page on a phone are both this. */
export function RepoResults({
  search,
  loaded,
  listId,
  computers,
  usedBy,
  onRepo,
  onMake,
  onLeave,
  keyed,
}: {
  search: RepoSearch;
  loaded: boolean;
  listId: string;
  /** The computers that have a repository checked out, in words. */
  computers: (repo: string) => string;
  /** The project that has a repository, by its id. */
  usedBy: (project: string) => string;
  onRepo: (repo: string) => void;
  /** Absent where no repository can be made. */
  onMake?: (owner: string, name: string) => void;
  /** Off to GitHub to give the App access: the list may be longer on the way back. */
  onLeave: () => void;
  /** The arrow keys move through the rows, so one is marked. */
  keyed: boolean;
}) {
  const { found, active, setActive, query } = search;
  const list = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (keyed && active >= 0) list.current?.querySelector(".rprow.on")?.scrollIntoView({ block: "nearest" });
  }, [keyed, active]);
  if (!loaded)
    return (
      <div className="rpload" role="status" aria-label="Loading repositories" data-testid="repos-loading">
        {["46%", "62%", "38%", "54%"].map((width) => (
          <i key={width} style={{ width }} />
        ))}
      </div>
    );
  const side = (r: Repository) =>
    r.takenBy
      ? usedBy(r.takenBy) || "Another project"
      : [r.private ? "" : "Public", computers(r.name)].filter(Boolean).join(" · ");
  const making = keyed && active === found.free.length;
  return (
    <>
      {found.owners.length > 1 && (
        <Owners search={search} total={found.owners.reduce((n, o) => n + o.count, 0)} />
      )}
      <div className="rplist" ref={list} id={listId} role="listbox" aria-label="Repositories">
        {found.groups.map((g) => (
          <div key={g.head} role="group" aria-label={g.head}>
            <div className="rphead">{g.head}</div>
            {g.items.map((r) => {
              const i = found.free.indexOf(r);
              const on = keyed && i === active;
              return (
                <button
                  type="button"
                  key={r.name}
                  id={i >= 0 ? `${listId}-${i}` : undefined}
                  className={on ? "rprow on" : "rprow"}
                  role="option"
                  aria-selected={on}
                  tabIndex={keyed ? -1 : 0}
                  disabled={i < 0}
                  onClick={() => onRepo(r.name)}
                  onMouseMove={() => i !== active && setActive(i)}
                  data-testid="repo"
                >
                  <RepoMark secret={r.private} />
                  <span className="rptext">
                    <RepoName repo={r.name} query={query} />
                    <span className="rpside">{side(r)}</span>
                  </span>
                </button>
              );
            })}
          </div>
        ))}
        {found.groups.length === 0 && <Nothing search={search} />}
      </div>
      <div className="rpend">
        {onMake && found.make && (
          <button
            type="button"
            id={`${listId}-${found.free.length}`}
            className={making ? "rprow on" : "rprow"}
            onClick={() => found.make && onMake(found.make.owner, found.make.name)}
            onMouseMove={() => setActive(found.free.length)}
            data-testid="make-repository"
          >
            <Icon name="plus" size="s" />
            <span className="rptext">
              <span className="rpname">
                {found.make.name ? `Make ${found.make.owner}/${found.make.name}` : "Make a new repository"}
              </span>
              <span className="rpside">New, private</span>
            </span>
          </button>
        )}
        <Access onLeave={onLeave} />
      </div>
    </>
  );
}

function Owners({ search, total }: { search: RepoSearch; total: number }) {
  return (
    <div className="rpowners" role="group" aria-label="Owner">
      {[{ name: "", count: total }, ...search.found.owners].map((o) => (
        <button
          type="button"
          key={o.name}
          aria-pressed={search.owner === o.name}
          onClick={() => search.setOwner(o.name)}
          data-testid="repo-owner"
        >
          {o.name || "All"} <span>{o.count}</span>
        </button>
      ))}
    </div>
  );
}

function Nothing({ search }: { search: RepoSearch }) {
  const { link } = search.found;
  const words = search.query.trim();
  const where = search.owner ? ` in ${search.owner}` : "";
  const title = words ? `No results for “${words}”${where}` : "No repositories yet";
  return (
    <div className="rpnone" data-testid="repos-none">
      <b>{link ? `The GitHub App can’t reach ${link}` : title}</b>
      <span>
        {link
          ? "Give the App access to it on GitHub and it shows here."
          : "The list is every repository the GitHub App can reach."}
      </span>
    </div>
  );
}

/** Where the App gets access to one more repository: GitHub's page for the broker's owner, words for anyone else. */
function Access({ onLeave }: { onLeave: () => void }) {
  const view = useGithubApp();
  if (view.who === "loading") return <span className="rpaccess" />;
  if (view.who === "other" || !view.status.installUrl)
    return (
      <span className="rpaccess">Missing one? The broker’s owner gives the GitHub App access to it.</span>
    );
  return (
    <a
      className="rpaccess"
      href={view.status.installUrl}
      target="_blank"
      rel="noopener noreferrer"
      onClick={onLeave}
      data-testid="repo-access"
    >
      <Icon name="link" size="s" />
      Missing one? Give the GitHub App access
    </a>
  );
}
