import type { ArtifactVm } from "@app/client";
import { useView } from "../../hooks/useClient.ts";
import { when } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { FileCard, FileLine, PlainRow } from "../files/FileCard.tsx";
import { Paper } from "../files/Paper.tsx";
import { useUnseen } from "./seen.ts";
import { ArtifactThumb } from "./Thumb.tsx";
import { artifactPath } from "./words.ts";

export function ArtifactMade({ a, as }: { a: ArtifactVm; as: "card" | "line" | "row" }) {
  const unseen = useUnseen()(a);
  const Made = as === "card" ? FileCard : as === "line" ? FileLine : PlainRow;
  return (
    <Made
      name={a.title}
      by={a.threadTitle}
      at={when(a.updatedMs)}
      art={as === "row" ? undefined : <ArtifactThumb a={a} />}
      label={unseen ? `Open ${a.title}, updated` : `Open ${a.title}`}
      fresh={unseen}
      onClick={() => navigate(artifactPath(a.project, a.name))}
      testId="artifact-open"
    />
  );
}

export function ArtifactCard({
  project,
  a,
}: {
  project: string;
  a: { name: string; version: number; title: string; kind: string };
}) {
  const live = useView([`chat:${project}`], (c) => c.core.artifacts(project).find((x) => x.name === a.name));
  return (
    <FileCard
      name={a.title}
      art={live ? <ArtifactThumb a={live} /> : <Paper>{null}</Paper>}
      onClick={() => navigate(artifactPath(project, a.name))}
      testId="artifact-card"
    />
  );
}
