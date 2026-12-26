import type { ArtifactRefVm, FileRefVm } from "@app/client";
import { artifactPath, kindIcon, kindWord } from "../../components/artifacts/index.ts";
import { FileRow } from "../../components/files/FileRow.tsx";
import { iconOf } from "../../components/files/kind.ts";
import { base, line, size, trail } from "../../components/files/words.ts";
import { useView } from "../../hooks/useClient.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";

const none: never[] = [];

export function Made({
  project,
  files = none,
  artifacts = none,
}: {
  project: string;
  files?: FileRefVm[];
  artifacts?: ArtifactRefVm[];
}) {
  const known = useView(artifacts.length ? [`chat:${project}`] : none, (c) =>
    artifacts.length ? c.core.artifacts(project) : none,
  );
  if (!files.length && !artifacts.length) return null;
  return (
    <div className="card group" data-testid="made">
      {artifacts.map((a) => (
        <FileRow
          key={a.name}
          icon={kindIcon(a.kind)}
          name={known.find((x) => x.name === a.name)?.title ?? a.title}
          line={kindWord(a.kind)}
          onClick={() => navigate(artifactPath(project, a.name))}
          testId="artifact-card"
        />
      ))}
      {files.map((f) => (
        <FileRow
          key={f.path}
          icon={iconOf(f.path, f.mime)}
          name={base(f.path)}
          line={line([trail(f.path), f.size > 0 ? size(f.size) : ""])}
          onClick={() => openFile({ project, path: f.path })}
          testId="file-chip"
        />
      ))}
    </div>
  );
}
