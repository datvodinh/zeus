import type { PullVm } from "@app/client";
import { navigate } from "../../lib/router.ts";
import { GitMark } from "./GitMark.tsx";

/** A pull request named in a message: its mark and number, and nothing else. */
export function PullChip({
  repo,
  number,
  pulls,
  base,
}: {
  repo: string;
  number: number;
  pulls: PullVm[];
  /** The chat or thread it sits in. */
  base: string;
}) {
  const p = pulls.find((x) => x.repo === repo && x.number === number);
  return (
    <button
      type="button"
      className="gchip"
      aria-label={`Pull request ${number}${p ? `, ${p.state}` : ""}`}
      onClick={() => navigate(`${base}/pr/${repo}/${number}`)}
      data-testid="pull-chip"
    >
      <GitMark state={p?.state ?? ""} />
      <span className="mono">#{number}</span>
    </button>
  );
}
