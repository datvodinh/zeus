import { Icon } from "@app/ui";
import { navigate } from "../../lib/router.ts";
import { artifactPath, kindIcon, kindWord } from "./words.ts";

/** An artifact under a message, or where its thread published it: the kind's tile, the title and the version the
 * message reports. It opens the artifact at its live version. */
export function ArtifactCard({
  project,
  a,
}: {
  project: string;
  a: { name: string; version: number; title: string; kind: string };
}) {
  return (
    <button
      type="button"
      className="acard"
      onClick={() => navigate(artifactPath(project, a.name))}
      data-testid="artifact-card"
    >
      <span className="atile">
        <Icon name={kindIcon(a.kind)} />
      </span>
      <span className="acardt">
        <b>{a.title}</b>
        <small>
          {kindWord(a.kind)} · <span className="mono">v{a.version}</span>
        </small>
      </span>
    </button>
  );
}
