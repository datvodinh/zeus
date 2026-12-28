import type { ApprovalVm, InboxView, LoginVm, QuestionVm } from "@app/client";
import { isMachineAsk } from "../../feed/question/answers.ts";
import { nice } from "../../lib/format.ts";
import { loginWords, oneLine, stepWords } from "./words.ts";

export type Item = { id: string; createdMs: number } & (
  | { kind: "question"; q: QuestionVm; step?: ApprovalVm }
  | { kind: "step"; a: ApprovalVm }
  | { kind: "login"; l: LoginVm }
);

export function inboxItems(inbox: InboxView, out: (id: string) => boolean): Item[] {
  const asked = new Set(inbox.questions.map((x) => x.id));
  const items: Item[] = [
    ...inbox.questions.flatMap((q): Item[] => {
      const step = inbox.pending.find((a) => a.question === q.id);
      return out(q.id) ? [] : [{ kind: "question", id: q.id, createdMs: q.createdMs, q, step }];
    }),
    ...inbox.pending
      .filter((a) => !out(a.id) && !(a.question && asked.has(a.question)))
      .map((a): Item => ({ kind: "step", id: a.id, createdMs: a.createdMs, a })),
    ...inbox.logins
      .filter((l) => !out(l.id))
      .map((l): Item => ({ kind: "login", id: l.id, createdMs: l.createdMs, l })),
  ];
  return items.toSorted((x, y) => y.createdMs - x.createdMs);
}

export const named = (items: Item[], id: string): Item | undefined =>
  items.find((it) => it.id === id || (it.kind === "question" && it.step?.id === id));

export interface About {
  ask: string;
  from: string;
  project: string;
  thread: string;
  /** The one thing its row adds: what would run, the code to compare or the code to type. */
  fact: string;
  /** Whose page it is where no chat asks: a machine, and what it is to you. */
  machine?: string;
  kind?: string;
}

export function aboutOf(it: Item): About {
  switch (it.kind) {
    case "login":
      return {
        ask: loginWords(it.l),
        from: it.l.machineName,
        project: "",
        thread: "",
        fact: it.l.code,
        machine: it.l.machineName,
        kind: it.l.machine === "coordinator" ? undefined : "Machine",
      };
    case "question":
      return {
        ask: nice(it.q.items[0]?.prompt ?? ""),
        from: it.q.projectName || "Your project",
        project: it.q.project,
        thread: it.q.thread,
        fact: isMachineAsk(it.q) ? "" : oneLine(it.q.detail),
      };
    case "step": {
      const w = stepWords(it.a);
      return {
        ask: w.q,
        from: it.a.projectName || (it.a.action === "pair" ? "New machine" : "Your project"),
        project: it.a.project,
        thread: it.a.thread,
        fact: w.code ?? oneLine(w.cmd ?? ""),
        machine: w.machine,
        kind: w.machine && "New machine",
      };
    }
  }
}
