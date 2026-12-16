import type { ArtifactVm } from "@app/client";
import { Icon } from "@app/ui";
import { navigate } from "../../lib/router.ts";
import { artifactPath, kindIcon } from "./words.ts";

/** An artifact under the thread that made it, in the Overview: the chip opens the artifact, the row the thread. */
export function ArtifactChip({ a }: { a: ArtifactVm }) {
  return (
    <button
      type="button"
      className="chip achip"
      onClick={() => navigate(artifactPath(a.project, a.name))}
      data-testid="artifact-chip"
    >
      <Icon name={kindIcon(a.kind)} size="xs" />
      <span>{a.title}</span>
    </button>
  );
}
