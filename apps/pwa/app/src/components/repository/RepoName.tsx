import { Icon } from "@app/ui";
import { piecesOf } from "./search.ts";

/** A lock for a private repository, a globe for a public one. */
export function RepoMark({ secret }: { secret: boolean }) {
  return (
    <span className="rpmark" role="img" aria-label={secret ? "Private" : "Public"}>
      <Icon name={secret ? "lock" : "globe"} size="s" />
    </span>
  );
}

/** owner/name with the owner quiet and what the search found marked. */
export function RepoName({ repo, query = "" }: { repo: string; query?: string }) {
  return (
    <span className="rpname">
      {piecesOf(repo, query).map((p) => {
        const Tag = p.found ? "mark" : "span";
        return (
          <Tag key={p.at} className={p.owner ? "own" : undefined}>
            {p.text}
          </Tag>
        );
      })}
    </span>
  );
}
