import { Icon } from "@app/ui";

export function CommitChip({ sha, url }: { sha: string; url: string }) {
  return (
    <a className="gchip" href={url} target="_blank" rel="noreferrer" data-testid="commit-chip">
      <span className="gmark">
        <Icon name="commit" />
      </span>
      <span className="mono">{sha.slice(0, 7)}</span>
    </a>
  );
}
