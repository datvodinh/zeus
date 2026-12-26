import { cx } from "@app/ui";
import { piecesOf } from "./search.ts";

export function RepoName({ repo, query = "" }: { repo: string; query?: string }) {
  return (
    <span className="one block">
      {piecesOf(repo, query).map((p) => (
        <span key={p.at} className={cx(p.owner && !p.found && "t2", p.found && "hit") || undefined}>
          {p.text}
        </span>
      ))}
    </span>
  );
}
