import type { ApprovalVm, InboxView, LoginVm, QuestionVm } from "@app/client";
import { actionText, consequence, loginName, monoActions, threadWord } from "./words.ts";

/** One row of the Inbox (design system 65). A step that asks is one row, its question's; the row opens the step. */
export type Item =
  | { kind: "question"; id: string; open: string; createdMs: number; q: QuestionVm; step?: ApprovalVm }
  | { kind: "step"; id: string; open: string; createdMs: number; a: ApprovalVm }
  | { kind: "login"; id: string; open: string; createdMs: number; l: LoginVm };

/** Everything that waits for you, newest first, less what is held after an approve or deleted. */
export function inboxItems(inbox: InboxView, out: (id: string) => boolean): Item[] {
  const stepOf = (qid: string) => inbox.pending.find((a) => a.question === qid);
  const asked = new Set(inbox.questions.map((x) => x.id));
  const items: Item[] = [
    ...inbox.questions.flatMap((q): Item[] => {
      const step = stepOf(q.id);
      if (out(q.id) || (step && out(step.id))) return [];
      return [{ kind: "question", id: q.id, open: step?.id ?? q.id, createdMs: q.createdMs, q, step }];
    }),
    ...inbox.pending
      .filter((a) => !out(a.id) && !(a.question && asked.has(a.question)))
      .map((a): Item => ({ kind: "step", id: a.id, open: a.id, createdMs: a.createdMs, a })),
    ...inbox.logins.map((l): Item => ({ kind: "login", id: l.id, open: l.id, createdMs: l.createdMs, l })),
  ];
  return items.toSorted((x, y) => y.createdMs - x.createdMs);
}

export type RowWords = { project: string; projectId: string; ask: string; from: string; fromMono: boolean };

/** What a row says: the project, the ask, and where it comes from. */
export function rowWords(it: Item): RowWords {
  if (it.kind === "login")
    return {
      project: it.l.machineName,
      projectId: "",
      ask: `Sign in to ${loginName(it.l.harness)}${it.l.machine === "coordinator" ? " for the coordinator" : ""}`,
      from: it.l.code,
      fromMono: true,
    };
  if (it.kind === "question") {
    const q = it.q;
    return {
      project: q.projectName || "Coordinator",
      projectId: q.project,
      ask: q.items[0]?.prompt ?? "",
      from: q.from === "coordinator" ? "Coordinator" : q.threadTitle,
      fromMono: false,
    };
  }
  const a = it.a;
  const mono = monoActions.has(a.action);
  const where = threadWord(a);
  return {
    project: a.projectName || (a.action === "pair" ? "New machine" : "Approval"),
    projectId: a.project,
    ask: mono ? consequence(a) || actionText(a) : actionText(a),
    from: where || (mono ? actionText(a) : ""),
    fromMono: !where && mono,
  };
}
