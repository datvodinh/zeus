import type { Schedule, ScheduleRun } from "@app/protocol";
import { dayTime, took as lasted } from "../../lib/format.ts";

export const tellWord: Record<string, string> = {
  always: "Every time",
  on_failure: "If it fails",
  never: "Never",
};

const stateWord: Record<string, string> = {
  queued: "Waiting for a machine",
  running: "Working",
  failed: "Failed",
  missed: "Missed",
  skipped: "Skipped",
  canceled: "Stopped",
  timed_out: "Took too long",
};

export const ranAt = (r: ScheduleRun) => Number(r.forMs || r.startedMs);

export const isBad = (r: ScheduleRun) => r.state === "failed" || r.state === "timed_out";

export const isLive = (r: ScheduleRun) => r.state === "running" || r.state === "queued";

export function tookMs(r: ScheduleRun): number {
  if (!r.endedMs || !r.startedMs) return 0;
  return Math.max(0, Number(r.endedMs) - Number(r.startedMs));
}

export function took(r: ScheduleRun): string {
  const ms = tookMs(r);
  return ms >= 500 ? lasted(ms) : "";
}

export function result(r: ScheduleRun): string {
  if (r.state === "succeeded") return took(r) || "Done";
  const word = stateWord[r.state] ?? r.state;
  return r.state === "failed" && r.exitCode ? `${word}, exit ${r.exitCode}` : word;
}

export function resultLine(r: ScheduleRun): string {
  if (r.state === "running" && r.machineName) return `Working on ${r.machineName}`;
  return r.state === "succeeded" && took(r) ? `Done in ${took(r)}` : result(r);
}

export function nextWords(s: Schedule, now = Date.now()): string {
  if (s.state === "paused") return "Paused";
  if (s.state === "pending_approval") return "Needs you";
  return s.nextRunMs ? dayTime(Number(s.nextRunMs), now) : "Never";
}

export const limitsWith = (now = 600) =>
  [...new Set([60, 300, 600, 1800, 3600, now])]
    .toSorted((a, b) => a - b)
    .map((s) => ({ value: String(s), label: `${s / 60} min` }));
