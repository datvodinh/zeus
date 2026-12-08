import { navigate } from "../../lib/router.ts";
import { Seg } from "./Seg.tsx";

/** A project's Artifacts has two pages: the files in its folder, and the assets its threads made. */
export function ArtifactTabs({ project, on }: { project: string; on: "Files" | "Assets" }) {
  return (
    <span className="art-tabs">
      <Seg
        options={["Files", "Assets"] as const}
        value={on}
        onChange={(v) => navigate(`/p/${project}/artifacts/${v.toLowerCase()}`, true)}
        testIds={(v) => `artifacts-${v.toLowerCase()}`}
      />
    </span>
  );
}
