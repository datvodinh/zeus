import type { ArtifactBodyVm, ArtifactVm } from "@app/client";
import { useMemo } from "react";
import { useClient } from "../../../hooks/useClient.ts";
import { useText } from "../load.ts";
import { fileURL } from "../words.ts";

/** What draws a version: an artifact's live record, or an older version's own kind and entry. */
export type Version = Pick<ArtifactVm, "project" | "name" | "version" | "kind" | "entry" | "title">;

/** The kinds the app draws itself from the core's view of the entry. */
export const typedKind = (kind: string) =>
  kind === "deck" || kind === "table" || kind === "chart" || kind === "diagram" || kind === "media";

/** A media artifact that is one picture, video or sound has no entry to read. */
const lone = (v: Version) => v.kind === "media" && v.entry !== "media.json";

/** A version's body as the core reads it from the entry; null while the entry loads, and when `on` is false (a page,
 * which the app never reads). */
export function useBody(
  v: Version,
  on = true,
): { body: ArtifactBodyVm | null; err: string; retry: () => void } {
  const c = useClient();
  const t = useText(!on || lone(v) ? "" : fileURL(v.project, v.name, v.version));
  const { kind, entry } = v;
  const body = useMemo(
    () => (!on || t.text === null ? null : c.core.artifactBody(kind, entry, t.text)),
    [c, on, kind, entry, t.text],
  );
  return { body, err: t.err, retry: t.retry };
}

/** The anchors a body's parts carry, which comments pin to. */
export function anchorsOf(b: ArtifactBodyVm | null): string[] {
  if (!b) return [];
  return [
    ...b.slides.map((s) => s.anchor),
    ...(b.table?.rows.map((r) => r.anchor) ?? []),
    ...(b.diagram?.nodes.map((n) => n.anchor) ?? []),
    ...b.items.map((i) => i.anchor),
    ...b.sections.map((s) => s.anchor).filter(Boolean),
  ];
}
