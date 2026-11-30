import type { ChangesVm } from "@app/client";
import { Icon } from "@app/ui";
import { counts, files } from "../../lib/git.ts";
import { navigate } from "../../lib/router.ts";

/** How much a thread changes; opens its work before it is a pull request. */
export function ChangesChip({ thread, changes }: { thread: string; changes: ChangesVm }) {
  return (
    <button
      type="button"
      className="gchip changes"
      onClick={() => navigate(`/t/${thread}/changes`)}
      data-testid="changes-chip"
    >
      <span className="gmark">
        <Icon name="changes" />
      </span>
      <b>{files(changes.files)}</b>
      <span className="mono l2">{counts(changes)}</span>
    </button>
  );
}
