import { Icon, type IconName } from "@app/ui";

const marks: Record<string, IconName> = {
  open: "pr",
  merged: "prMerged",
  closed: "prClosed",
  draft: "prDraft",
};

/** A pull request's mark: its shape and color are the state. Unknown is neutral. */
export function GitMark({ state }: { state: string }) {
  return (
    <span className={`gmark ${state || "unknown"}`} data-testid="git-mark" data-state={state || "unknown"}>
      <Icon name={marks[state] ?? "pr"} />
    </span>
  );
}
