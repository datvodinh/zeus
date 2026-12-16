import { useEffect, useState } from "react";
import { openURL } from "./words.ts";

const failed = (status: number) =>
  new Error(status === 404 ? "It’s no longer there." : "Couldn’t reach the project’s computer.");

const pages = new Map<string, { url: string; expires: number }>();

/** A signed address of one version's page on the content host. One is used again until ten minutes before it
 * stops opening, so a page that loads a file late still gets it. */
export async function openPage(project: string, name: string, version: number): Promise<string> {
  const k = `${project}/${name}@${version}`;
  const hit = pages.get(k);
  if (hit && hit.expires - Date.now() > 10 * 60_000) return hit.url;
  const r = await fetch(openURL(project, name, version));
  if (!r.ok) throw failed(r.status);
  const j = (await r.json()) as { url: string; expires_ms: number };
  pages.set(k, { url: j.url, expires: j.expires_ms });
  return j.url;
}

/** Forgets every address, for a test. */
export function resetPages(): void {
  pages.clear();
}

/** The address of a version's page, once the broker signed it. */
export function usePage(project: string, name: string, version: number) {
  const [url, setUrl] = useState("");
  const [err, setErr] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    setUrl("");
    setErr("");
    openPage(project, name, version)
      .then((u) => live && setUrl(u))
      .catch((e: Error) => live && setErr(e.message));
    return () => {
      live = false;
    };
  }, [project, name, version, n]);
  return { url, err, retry: () => setN((x) => x + 1) };
}

/** A file's text; null while it loads. */
export function useText(url: string) {
  const [text, setText] = useState<string | null>(null);
  const [err, setErr] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => {
    let live = true;
    setText(null);
    setErr("");
    fetch(url)
      .then(async (r) => {
        if (!r.ok) throw failed(r.status);
        const t = await r.text();
        if (live) setText(t);
      })
      .catch((e: Error) => live && setErr(e.message));
    return () => {
      live = false;
    };
  }, [url, n]);
  return { text, err, retry: () => setN((x) => x + 1) };
}
