import type { Item, ThreadView, ThreadVm } from "@app/client";
import { useLayoutEffect, useRef, useState } from "react";
import { type Mood, type Work, work } from "../components/glass/index.ts";
import { workIn } from "../components/thread/doing.ts";
import { stateOf } from "../components/thread/state.ts";
import { took } from "../lib/format.ts";
import { bookkeeping, type Tool } from "./calls/group.ts";
import { isRunning, kindOf, titleOf } from "./calls/words.ts";

export interface Now {
  mood?: Mood;
  item: string;
  words: string;
  lingers: number;
}

const RECENT = 24;
const LEAST = 900;
const FADE = 180;
const LONG = 60_000;

const kinds: Record<string, Work> = {
  execute: "run",
  read: "read",
  edit: "write",
  search: "search",
  fetch: "search",
  computer: "screen",
  mcp: "tool",
};

export const says = (words = "", lingers = 0): Now => ({ item: "", words, lingers });

const doing = (of: Work, words = work[of].words): Now => ({ ...says(words), ...work[of], words });

const runs = (it: Item): it is Tool => it.type === "tool" && isRunning(it) && !bookkeeping(it);

export function inHand(items: Item[]): Now {
  const last = items.at(-1);
  if (last?.type === "relay")
    return doing("send", `To ${last.thread ? last.threadTitle || "the thread" : "the coordinator"}`);
  if (last?.type === "agent" || (last?.type === "message" && last.author === "coordinator"))
    return doing("write");
  const call = items.slice(-RECENT).findLast(runs);
  if (!call) return doing("think");
  const words = titleOf(call, true);
  return doing(kinds[kindOf(call)] ?? workIn(words), words);
}

export interface ChatIs {
  items: Item[];
  working: boolean;
  sends: boolean;
  listens: boolean;
  /** How long the coordinator has been at it. */
  ms?: number;
}

export function chatNow({ items, working, sends, listens, ms = 0 }: ChatIs): Now {
  const last = items.at(-1);
  if (!working && !sends) return says("", last?.type === "message" && last.author === "human" ? 4000 : 700);
  const now = working ? inHand(items) : doing("think");
  if (working && ms >= LONG) now.words = `${now.words}, ${took(ms)}`;
  return listens ? { ...now, mood: "listen", item: "" } : now;
}

export function lastTurn(items: Item[]): number {
  const end = items.findLastIndex((it) => it.type === "turnEnd");
  const start = items.slice(0, Math.max(0, end)).findLast((it) => it.type === "you" || it.type === "started");
  return start ? (items[end]?.tsMs ?? 0) - start.tsMs : 0;
}

export function threadNow(tv: ThreadView, t: ThreadVm, asks: boolean, beside: boolean): Now {
  if (beside) return says(t.latest);
  switch (stateOf(t, asks)) {
    case "asks":
      return says(t.signIn ? t.reason || "Waits for you to sign in" : "");
    case "busy":
      return inHand(tv.items);
    case "waits":
      return says(tv.runs.length ? "Starting" : "Waiting for a machine");
    case "paused":
      return says(t.reason && t.reason !== "Paused by you" ? t.reason : "Paused");
    case "failed":
      return says();
    case "done": {
      if (t.state === "review_ready") return says("Ready for review");
      const ms = lastTurn(tv.items);
      return says(ms > 0 ? `Done in ${took(ms)}` : "Done");
    }
  }
}

const same = (a: Now, b: Now) => a.mood === b.mood && a.item === b.item && a.words === b.words;

interface Stands {
  now: Now;
  is?: "new" | "goes";
}

export function useSteady(to: Now): Stands {
  const [at, setAt] = useState<Stands>({ now: to });
  const since = useRef(0);
  const key = `${to.mood} ${to.item} ${to.lingers} ${to.words}`;
  useLayoutEffect(() => {
    const was = at.now;
    const show = (is?: "new") => {
      since.current = performance.now();
      setAt({ now: to, is });
    };
    if (same(was, to)) return at.is === "goes" ? setAt({ now: was }) : undefined;
    if (!was.words) return show("new");
    if (to.words) {
      const left = was.mood && to.mood && at.is !== "goes" ? since.current + LEAST - performance.now() : 0;
      if (left <= 0) return show();
      const late = setTimeout(show, left);
      return () => clearTimeout(late);
    }
    let late = setTimeout(
      () => {
        setAt({ now: was, is: "goes" });
        late = setTimeout(show, FADE);
      },
      was.mood ? to.lingers : 0,
    );
    return () => clearTimeout(late);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for where it goes, and it starts from what stands
  }, [key]);
  return at;
}
