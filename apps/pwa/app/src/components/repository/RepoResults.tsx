import { cx, Icon, Rows } from "@app/ui";
import { type ReactNode, useEffect, useRef } from "react";
import { RepoName } from "./RepoName.tsx";
import type { NewRepository } from "./RepositoryPicker.tsx";
import type { Found, Made, Repository } from "./search.ts";
import { useGithubApp } from "./useGithubApp.ts";

export function RepoResults({
  found,
  query,
  repo,
  fresh,
  at,
  computers,
  usedBy,
  onRepo,
  onLeave,
}: {
  found: Found;
  query: string;
  repo: string;
  fresh?: NewRepository;
  at: number;
  computers: (repo: string) => string;
  usedBy: (project: string) => string;
  onRepo: (repo: string) => void;
  onLeave: () => void;
}) {
  const list = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (at >= 0) list.current?.querySelector("[data-at]")?.scrollIntoView({ block: "nearest" });
  }, [at]);
  const about = (r: Repository) =>
    r.takenBy
      ? usedBy(r.takenBy) || "Another project"
      : [r.private ? "" : "Public", computers(r.name)].filter(Boolean).join(", ");
  const several = found.make.length > 1;
  return (
    <div className="repo-list" ref={list}>
      {fresh && found.make.length > 0 && (
        <Rows>
          {found.make.map((m, i) => (
            <Pick
              key={m.owner}
              on={fresh.chosen && fresh.owner === m.owner && fresh.name === m.name}
              at={at === i}
              sub={newWords(m, several)}
              onPick={() => fresh.onMake(m)}
              testId="make-repository"
            >
              {m.name ? <RepoName repo={`${m.owner}/${m.name}`} /> : "New repository"}
            </Pick>
          ))}
        </Rows>
      )}
      {found.groups.map((g) => (
        <Rows key={g.head} head={g.head}>
          {g.items.map((r) => (
            <Pick
              key={r.name}
              on={repo === r.name}
              at={at >= 0 && at === found.make.length + found.free.indexOf(r)}
              sub={about(r)}
              disabled={!!r.takenBy}
              onPick={() => onRepo(r.name)}
              testId="repo"
            >
              <RepoName repo={r.name} query={query} />
            </Pick>
          ))}
        </Rows>
      ))}
      {found.free.length === 0 && (query.trim() || !fresh) && (
        <Missing link={found.link} query={query.trim()} />
      )}
      <Access onLeave={onLeave} />
    </div>
  );
}

const newWords = (m: Made, several: boolean) =>
  m.name ? "New, private" : several ? `Private, in ${m.owner}` : "Private, named after the project";

function Pick({
  on,
  at,
  sub,
  disabled,
  onPick,
  testId,
  children,
}: {
  on: boolean;
  at: boolean;
  sub: string;
  disabled?: boolean;
  onPick: () => void;
  testId: string;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={on}
      className={cx("k-pick", on && "k-on", at && "at")}
      disabled={disabled}
      onClick={onPick}
      data-at={at || undefined}
      data-testid={testId}
    >
      <span className="grow">
        {children}
        {sub && <span className="t-sub t2 one block">{sub}</span>}
      </span>
      {on && <Icon name="check" size={16} weight={2.5} />}
    </button>
  );
}

function Missing({ link, query }: { link: string; query: string }) {
  return (
    <p className="note" data-testid="repos-none">
      {link
        ? `The GitHub App can’t reach ${link}. Give it access on GitHub and it shows here.`
        : query
          ? `Nothing for “${query}”`
          : "No repositories yet"}
    </p>
  );
}

function Access({ onLeave }: { onLeave: () => void }) {
  const view = useGithubApp();
  if (view.who === "loading") return null;
  if (view.who === "other" || !view.status.installUrl)
    return <p className="note">Missing one? The broker’s owner gives the GitHub App access to it.</p>;
  return (
    <p className="note">
      Missing one?{" "}
      <a
        className="link"
        href={view.status.installUrl}
        target="_blank"
        rel="noopener noreferrer"
        onClick={onLeave}
        data-testid="repo-access"
      >
        Give the GitHub App access
      </a>
    </p>
  );
}
