import type { ArtifactVm } from "@app/client";
import type { IconName } from "@app/ui";

const kinds: Record<string, [string, IconName]> = {
  html: ["Page", "window"],
  deck: ["Slides", "slides"],
  table: ["Table", "table"],
  chart: ["Chart", "bars"],
  diagram: ["Diagram", "flow"],
  media: ["Pictures", "image"],
};

export const kindWord = (kind: string) => kinds[kind]?.[0] ?? "Document";
export const kindIcon = (kind: string): IconName => kinds[kind]?.[1] ?? "docText";

export const artifactPath = (project: string, name: string) =>
  `/p/${encodeURIComponent(project)}/artifacts/${encodeURIComponent(name)}`;

const route = (project: string, name: string, what: string) =>
  `/v1/artifacts/${encodeURIComponent(project)}/${encodeURIComponent(name)}/${what}`;

export function fileURL(project: string, name: string, version: number, path = ""): string {
  const q = new URLSearchParams({ version: String(version) });
  if (path) q.set("path", path);
  return `${route(project, name, "raw")}?${q.toString()}`;
}

export const openURL = (project: string, name: string, version: number) =>
  `${route(project, name, "open")}?version=${version}`;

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
  return out.length ? out.map(plain).join("/") : undefined;
}

export const pictures = (a: Pick<ArtifactVm, "project" | "name" | "version" | "entry">) => (src: string) => {
  const p = bundlePath(a.entry, src);
  return p ? fileURL(a.project, a.name, a.version, p) : undefined;
};

function plain(s: string): string {
  try {
    return decodeURIComponent(s);
  } catch {
    return s;
  }
}
