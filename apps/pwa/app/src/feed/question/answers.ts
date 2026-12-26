import type { AnswerVm, QuestionItemVm, QuestionVm } from "@app/client";
import { nice } from "../../lib/format.ts";
import { firstLine } from "../actions/actions.ts";

const ALLOW_ONCE = 0;
export const ALWAYS_ALLOW = 1;

export type From = "chat" | "inbox" | "thread";

export function isMachineAsk(q: QuestionVm): boolean {
  return q.action === "machine" && q.machines.length > 0 && q.machines.length === q.items.length;
}

export const isConfirm = (q: QuestionVm) =>
  q.from === "policy" && !isMachineAsk(q) && q.items.length === 1 && q.items[0]?.options.length === 2;

export const questionLine = (q?: QuestionVm) => firstLine(nice(q?.items[0]?.prompt ?? ""));

export const askingOf = (open: QuestionVm[]): ReadonlySet<string> => new Set(open.map((q) => q.thread));

export function systemName(os: string): string {
  return { macos: "macOS", darwin: "macOS", linux: "Linux", windows: "Windows" }[os.toLowerCase()] ?? os;
}

export const mainOf = (q: QuestionVm, it: QuestionItemVm): number =>
  isMachineAsk(q) ? ALLOW_ONCE : it.recommended;

export const blank = (q: QuestionVm): AnswerVm[] => q.items.map(() => ({ chosen: [], text: "" }));

export function pick(answers: AnswerVm[], k: number, i: number, multi: boolean): AnswerVm[] {
  return answers.map((a, at) => {
    if (at !== k) return a;
    if (!multi) return { chosen: [i], text: "" };
    return { ...a, chosen: a.chosen.includes(i) ? a.chosen.filter((x) => x !== i) : [...a.chosen, i] };
  });
}

export function saidOf(q: QuestionVm, k: number, a: AnswerVm | undefined): string {
  const labels = (a?.chosen ?? []).map((i) => nice(q.items[k]?.options[i]?.label ?? "")).filter(Boolean);
  return [labels.join(", "), a?.text ?? ""].filter(Boolean).join("\n");
}

export function outcome(q: QuestionVm, answers: AnswerVm[]): string {
  const at = answers[0]?.chosen[0];
  if (answers.length > 1 || at === undefined) return "Answered";
  if (isMachineAsk(q)) return ["Allowed once", "Always allowed", "Not allowed"][at] ?? "Answered";
  return isConfirm(q) ? (at === 0 ? "Allowed" : "Not allowed") : "Answered";
}

export function closedWords(q: QuestionVm, from: string): string {
  if (!q.answeredFrom) return "Closed";
  if (q.answeredFrom === from) return "Deleted";
  return `Deleted in the ${q.answeredFrom === "inbox" ? "Inbox" : q.answeredFrom}`;
}
