import { type RefObject, useEffect, useState } from "react";
import { rawURL } from "./words.ts";

const MOST = 64 * 1024;
const kept = new Map<string, Promise<string>>();

export function resetPeeks() {
  kept.clear();
}

async function read(project: string, path: string): Promise<string> {
  const r = await fetch(rawURL(project, path));
  if (!r.ok) throw new Error(String(r.status));
  return (await r.text()).slice(0, 4000);
}

function useSeen(box: RefObject<HTMLElement | null>, on: boolean): boolean {
  const [seen, setSeen] = useState(false);
  useEffect(() => {
    const el = box.current;
    if (!on || seen || !el || typeof IntersectionObserver === "undefined") return;
    const near = new IntersectionObserver((all) => all.some((x) => x.isIntersecting) && setSeen(true), {
      rootMargin: "200px",
    });
    near.observe(el);
    return () => near.disconnect();
  }, [box, on, seen]);
  return seen;
}

export function usePeek(
  box: RefObject<HTMLElement | null>,
  file: { project: string; path: string; size: number; version: number },
  on: boolean,
): string {
  const [text, setText] = useState("");
  const seen = useSeen(box, on && file.size <= MOST);
  const { project, path, version } = file;
  useEffect(() => {
    if (!seen) return;
    let live = true;
    const key = `${project}:${path}@${version}`;
    const reading = kept.get(key) ?? read(project, path);
    kept.set(key, reading);
    reading.then((t) => live && setText(t)).catch(() => kept.delete(key));
    return () => {
      live = false;
    };
  }, [seen, project, path, version]);
  return text;
}
