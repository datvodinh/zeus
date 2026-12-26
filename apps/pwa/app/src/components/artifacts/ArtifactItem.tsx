import type { ArtifactVm } from "@app/client";
import { when } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { FileRow } from "../files/FileRow.tsx";
import { useUnseen } from "./seen.ts";
import { artifactPath, kindIcon } from "./words.ts";

export function ArtifactItem({ a }: { a: ArtifactVm }) {
  const unseen = useUnseen()(a);
  return (
    <FileRow
      icon={kindIcon(a.kind)}
      name={a.title}
      line={a.threadTitle}
      at={when(a.updatedMs)}
      fresh={unseen}
      label={unseen ? `Open ${a.title}, updated` : `Open ${a.title}`}
      onClick={() => navigate(artifactPath(a.project, a.name))}
      testId="artifact-open"
    />
  );
}
