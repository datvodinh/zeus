export function CommitChip({ sha, url }: { sha: string; url: string }) {
  return (
    <a className="tag" href={url} target="_blank" rel="noreferrer" data-testid="commit-chip">
      {sha.slice(0, 7)}
    </a>
  );
}
