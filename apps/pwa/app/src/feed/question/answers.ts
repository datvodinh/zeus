import type { AnswerVm, QuestionVm } from "@app/client";

/** The options of every item of a machine ask, in the order the broker sends them. */
export const ALLOW_ONCE = 0;
export const ALWAYS_ALLOW = 1;
export const DONT_ALLOW = 2;

/** A project asks to use machines: one machine an item, each with the three fixed answers. */
export function isMachineAsk(q: QuestionVm): boolean {
  return q.action === "machine" && q.machines.length > 0 && q.machines.length === q.items.length;
}

export function systemName(os: string): string {
  return { macos: "macOS", darwin: "macOS", linux: "Linux", windows: "Windows" }[os.toLowerCase()] ?? os;
}

/** What an answered question folds to: the question in small, the answer, and whether the answer was a no. */
export interface Folded {
  small: string;
  said: string;
  no: boolean;
}

/** What an answer to a machine ask reads as once given. */
export function machineSaid(choice: number): string {
  return ["Allowed once", "Always allowed", "Not allowed"][choice] ?? "";
}

export function folded(q: QuestionVm, k: number, a: AnswerVm | undefined): Folded {
  const it = q.items[k];
  const pick = a?.chosen[0] ?? -1;
  const m = isMachineAsk(q) ? q.machines[k] : undefined;
  if (m) {
    const os = systemName(m.os);
    return { small: os ? `${m.name} · ${os}` : m.name, said: machineSaid(pick), no: pick === DONT_ALLOW };
  }
  const words = (a?.chosen ?? []).map((i) => it?.options[i]?.label ?? "").filter(Boolean);
  if (q.from === "policy" && a?.chosen.length === 1) {
    // A confirmation reads as what happened, not as the button's label.
    words.splice(0, 1, pick === 0 ? "Allowed" : "Not allowed");
  }
  if (a?.text) words.push(a.text);
  return {
    small: (q.from === "policy" && q.detail) || it?.header || it?.prompt || "",
    said: words.join(", "),
    no: q.from === "policy" && pick > 0,
  };
}

/** What a question closed without an answer says: deleted by you, and where, or closed with its thread. */
export function closedWords(q: QuestionVm, from: string): string {
  if (!q.answeredFrom) return "Closed";
  if (q.answeredFrom === from) return "Deleted";
  return `Deleted in the ${q.answeredFrom === "inbox" ? "Inbox" : q.answeredFrom}`;
}
