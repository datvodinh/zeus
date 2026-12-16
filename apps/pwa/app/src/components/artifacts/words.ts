import type { ArtifactVm } from "@app/client";
import type { IconName } from "@app/ui";
import { mark } from "../../lib/format.ts";

const kinds: Record<string, [string, IconName]> = {
  doc: ["Doc", "doc"],
  html: ["Page", "code"],
  deck: ["Deck", "monitor"],
  table: ["Table", "table"],
  chart: ["Chart", "bars"],
  diagram: ["Diagram", "flow"],
  media: ["Media", "image"],
};

/** What a person calls the kind: a doc, a page an agent made in HTML, a deck, a table, a chart, a diagram or media. */
export const kindWord = (kind: string) => kinds[kind]?.[0] ?? "Doc";

export const kindIcon = (kind: string): IconName => kinds[kind]?.[1] ?? "doc";

/** The line under an artifact's title: "Doc · v3 · 15:18". */
export const cardLine = (a: Pick<ArtifactVm, "kind" | "version" | "updatedMs">, now = Date.now()) =>
  [kindWord(a.kind), `v${a.version}`, mark(a.updatedMs, now)].filter(Boolean).join(" · ");

export const artifactPath = (project: string, name: string) =>
  `/p/${encodeURIComponent(project)}/artifacts/${encodeURIComponent(name)}`;

const route = (project: string, name: string, what: string) =>
  `/v1/artifacts/${encodeURIComponent(project)}/${encodeURIComponent(name)}/${what}`;

/** One file of a version, from the project's computer: the entry when path is empty. */
export function fileURL(project: string, name: string, version: number, path = ""): string {
  const q = new URLSearchParams({ version: String(version) });
  if (path) q.set("path", path);
  return `${route(project, name, "raw")}?${q.toString()}`;
}

export const openURL = (project: string, name: string, version: number) =>
  `${route(project, name, "open")}?version=${version}`;

/** A picture a doc names, as a path in its own folder beside the entry; nothing for an address elsewhere. */
export function bundlePath(entry: string, src: string): string | undefined {
  if (/^[a-z][a-z0-9+.-]*:/i.test(src) || src.startsWith("/") || src.startsWith("#")) return undefined;
  const dir = entry.includes("/") ? entry.slice(0, entry.lastIndexOf("/") + 1) : "";
  const out: string[] = [];
  for (const part of `${dir}${src.split(/[?#]/)[0] ?? ""}`.split("/")) {
    if (part === "" || part === ".") continue;
    if (part === "..") {
      if (!out.pop()) return undefined;
      continue;
    }
    out.push(part);
  }
  return out.length ? out.map((p) => decodeURIComponentSafe(p)).join("/") : undefined;
}

/** Where a version's pictures are: its own files, and nothing on another host. */
export const pictures = (a: Pick<ArtifactVm, "project" | "name" | "version" | "entry">) => (src: string) => {
  const p = bundlePath(a.entry, src);
  return p ? fileURL(a.project, a.name, a.version, p) : undefined;
};

function decodeURIComponentSafe(s: string): string {
  try {
    return decodeURIComponent(s);
  } catch {
    return s;
  }
}
