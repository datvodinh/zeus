import type { ThreadVm } from "@app/client";
import { preview } from "../search/preview.ts";

export type Is = "asks" | "busy" | "waits" | "paused" | "failed" | "done";

export function stateOf(t: ThreadVm, asked = false): Is {
  if (t.state === "failed") return "failed";
  if (asked || t.state === "needs_you") return "asks";
  if (t.rested || t.state === "done" || t.state === "review_ready") return "done";
  if (t.state === "paused") return "paused";
  return t.active ? "busy" : "waits";
}

export function lineOf(t: ThreadVm, is = stateOf(t)): string {
  const latest = preview(t.latest);
  switch (is) {
    case "failed":
      return t.reason || "Failed";
    case "asks":
      return (t.signIn && t.reason) || "Waits for you";
    case "paused":
      return t.reason || latest || "Paused";
    case "done":
      return t.scheduleLabel || latest || (t.state === "review_ready" ? "Ready for review" : "Done");
    case "waits":
      return t.reason || latest || "Starting";
    case "busy":
      return (t.planTotal > 0 && preview(t.planStep)) || latest || "Working";
  }
}

export const said: Record<Is, string> = {
  asks: "Needs you",
  busy: "At work",
  waits: "Waiting",
  paused: "Paused",
  failed: "Failed",
  done: "Done",
};
