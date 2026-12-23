import type { ArtifactVm, Client } from "@app/client";
import type { ArtifactVersionInfo } from "@app/protocol";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { mark } from "../../lib/format.ts";
import { toast } from "../../lib/toast.ts";

export const older = (live: ArtifactVm, v: ArtifactVersionInfo): ArtifactVm => ({
  ...live,
  version: v.version,
  kind: v.kind || live.kind,
  entry: v.entry || live.entry,
  title: v.title || live.title,
  note: v.note,
  thread: v.thread || live.thread,
  threadTitle: v.threadTitle || live.threadTitle,
  updatedMs: Number(v.createdMs),
  excerpt: "",
});

export async function openVersions(
  c: Client,
  a: ArtifactVm,
  live: ArtifactVm,
  from: HTMLElement,
  onShow: (v: ArtifactVm) => void,
) {
  if (!toggles(from)) return;
  try {
    const { versions } = await c.call(
      "artifactVersions",
      { project: a.project, name: a.name },
      "artifactVersions",
    );
    openMenu({
      from,
      label: "Versions",
      testId: "artifact-versions",
      items: versions.map((v) => ({
        label: `v${v.version}`,
        value: [v.note, mark(Number(v.createdMs))].filter(Boolean).join(", "),
        on: v.version === a.version,
        onSelect: () => onShow(v.version === live.version ? live : older(live, v)),
        testId: "artifact-version-row",
      })),
    });
  } catch (e) {
    toast((e as Error).message);
  }
}
