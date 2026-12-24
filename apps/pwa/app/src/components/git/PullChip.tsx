import type { PullVm } from "@app/client";
import { pullWords } from "../../lib/git.ts";
import { navigate } from "../../lib/router.ts";

export function PullChip({
  repo,
  number,
  pulls,
  base,
}: {
  repo: string;
  number: number;
  pulls: PullVm[];
  base: string;
}) {
  const p = pulls.find((x) => x.repo === repo && x.number === number);
  return (
    <button
      type="button"
      className="tag"
      aria-label={`Pull request ${number}${p ? `, ${p.state}` : ""}`}
      title={p && [p.title, pullWords(p)].filter(Boolean).join("\n")}
      onClick={() => navigate(`${base}/pr/${repo}/${number}`)}
      data-testid="pull-chip"
      data-state={p?.state || "unknown"}
    >
      #{number}
    </button>
  );
}
