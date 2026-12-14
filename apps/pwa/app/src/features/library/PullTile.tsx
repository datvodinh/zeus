import { useLoad } from "../../hooks/useClient.ts";
import { pullOf, type Tile } from "./pulls.ts";

const stateWord: Record<string, string> = {
  open: "Open",
  draft: "Draft",
  merged: "Merged",
  closed: "Closed",
};

/** One pull request, however many threads recorded it: its state and branches from GitHub, and who made it. */
export function PullTile({ tile, onClick }: { tile: Tile; onClick: () => void }) {
  const o = tile.first.output;
  const ref = pullOf(o.url);
  const pr = useLoad(
    (c) =>
      ref
        ? c.call("prGet", { project: tile.first.project, repo: ref.repo, number: ref.number }, "pullRequest")
        : Promise.resolve(undefined),
    [o.url, tile.first.project],
  ).data;
  const from = tile.threads.length > 1 ? `From ${tile.threads.length} threads` : tile.threads[0]?.title;
  return (
    <button type="button" className="mcard prtile" onClick={onClick} data-testid="library-tile">
      <div className="face">
        <span className="t-t3 mono" data-testid="pr-state">
          {(pr && stateWord[pr.state]) || "PR"}
        </span>
      </div>
      <div className="t">
        <b>{pr?.title ? `#${pr.number} ${pr.title}` : o.name}</b>
      </div>
      {pr?.head && <small data-testid="pr-branch">{`${pr.head} → ${pr.base}`}</small>}
      <small data-testid="pr-threads">{from}</small>
    </button>
  );
}
