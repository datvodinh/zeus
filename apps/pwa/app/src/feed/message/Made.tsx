import type { ArtifactRefVm, FileRefVm } from "@app/client";
import { ArtifactCard } from "../../components/artifacts/index.ts";
import { FileCards } from "../../components/files/SentFiles.tsx";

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
  const n = files.length + artifacts.length;
  if (!n) return null;
  return (
    <div className={n === 1 ? "made" : "files"}>
      {artifacts.map((a) => (
        <ArtifactCard key={a.name} project={project} a={a} />
      ))}
      <FileCards project={project} files={files} />
    </div>
  );
}
