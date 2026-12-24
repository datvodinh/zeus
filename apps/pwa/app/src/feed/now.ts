import type { Item, ThreadView, ThreadVm } from "@app/client";
import { useEffect, useRef, useState } from "react";
import { type Mood, type Work, work } from "../components/glass/index.ts";
import { workIn } from "../components/thread/doing.ts";
import { stateOf } from "../components/thread/state.ts";
import { took } from "../lib/format.ts";
import { bookkeeping, type Tool } from "./calls/group.ts";
import { isRunning, kindOf, titleOf } from "./calls/words.ts";

export interface Now {
  mood: Mood;
  item: string;
  words: string;
  live: boolean;
}

const RECENT = 24;

const kinds: Record<string, Work> = {
  execute: "run",
  read: "read",
  edit: "write",
  search: "search",
  fetch: "search",
  computer: "screen",
  mcp: "tool",
};

const still = (mood: Mood, words = "", item = ""): Now => ({ mood, item, words, live: false });

const doing = (of: Work, words = work[of].words): Now => ({
  mood: work[of].mood,
  item: work[of].item,
  words,
  live: true,
});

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
  asks: boolean;
  offline: boolean;
  failed: boolean;
  listens: boolean;
}

export function chatNow({ items, working, asks, offline, failed, listens }: ChatIs): Now {
  if (offline) return still("offline");
  if (listens) return still("listen");
  if (failed) return still("error");
  if (asks) return still("ask");
  return working ? inHand(items) : still("ready");
}

export function lastTurn(items: Item[]): number {
  const end = items.findLastIndex((it) => it.type === "turnEnd");
  const start = items.slice(0, Math.max(0, end)).findLast((it) => it.type === "you" || it.type === "started");
  return start ? (items[end]?.tsMs ?? 0) - start.tsMs : 0;
}

export function threadNow(tv: ThreadView, t: ThreadVm, asks: boolean, beside: boolean): Now {
  if (beside) return still("ready", t.latest);
  switch (stateOf(t, asks)) {
    case "asks":
      return still("ask", t.signIn ? t.reason || "Waits for you to sign in" : "");
    case "busy":
      return inHand(tv.items);
    case "waits":
      return still("queue", tv.runs.length ? "Starting" : "Waiting for a machine", "mug");
    case "paused":
      return still("sleep", t.reason && t.reason !== "Paused by you" ? t.reason : "Paused");
    case "failed":
      return still("error");
    case "done": {
      if (t.state === "review_ready") return still("ready", "Ready for review");
      const ms = lastTurn(tv.items);
      return still("ready", ms > 0 ? `Done in ${took(ms)}` : "Done");
    }
  }
}

const same = (a: Now, b: Now) =>
  a.mood === b.mood && a.item === b.item && a.words === b.words && a.live === b.live;

export function useSteady(now: Now, ms = 900): Now {
  const [shown, setShown] = useState(now);
  const since = useRef(0);
  const key = `${now.mood} ${now.item} ${now.live} ${now.words}`;
  const holds = now.live && shown.live;
  useEffect(() => {
    if (same(shown, now)) return;
    const show = () => {
      since.current = performance.now();
      setShown(now);
    };
    const left = holds ? since.current + ms - performance.now() : 0;
    if (left <= 0) return show();
    const t = setTimeout(show, left);
    return () => clearTimeout(t);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for now
  }, [key, shown, holds, ms]);
  return holds ? shown : now;
}
