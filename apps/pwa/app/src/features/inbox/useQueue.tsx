import { type ApprovalVm, type Client, stepped } from "@app/client";
import { type Look, useDesk } from "@app/ui";
import { type ReactNode, useEffect } from "react";
import { outcome } from "../../feed/question/answers.ts";
import { undoAnswer } from "../../feed/question/held.ts";
import { useClient } from "../../hooks/useClient.ts";
import { clearLook, useLooks } from "../../hooks/useLook.ts";
import { later } from "../../lib/later.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { useItems } from "./count.ts";
import { ItemAsk } from "./ItemAsk.tsx";
import { aboutOf, type Item, named } from "./items.ts";
import { stepWords } from "./words.ts";

export interface AskHead {
  who?: ReactNode;
  at?: ReactNode;
  look?: Look;
  alone?: boolean;
}

function refuse(c: Client, it: Item) {
  switch (it.kind) {
    case "question":
      return c.request("questionAnswer", { id: it.id, answers: [], from: "inbox", dismiss: true });
    case "step":
      return c.request("approvalResolve", { id: it.id, decision: "deny", scope: "once" });
    case "login":
      return c.request("signInClose", { machine: it.l.machine, harness: it.l.harness });
  }
}

const pathOf = (it: Item | undefined) => (it ? `/inbox/${encodeURIComponent(it.id)}` : "/inbox");

export const openItem = (it: Item | undefined) => navigate(pathOf(it), true);

/** All that waits, the one of it that is open, and what an answer does. An item that is done with opens the next. */
export function useQueue(id?: string) {
  const c = useClient();
  const wide = useDesk();
  const lookIn = useLooks();
  const { items, loaded } = useItems();
  const found = id ? named(items, id) : undefined;
  const shown = found ?? items[0];
  const missing = loaded && !!id && !found;
  useEffect(() => {
    if (missing) navigate("/inbox", true);
  }, [missing]);

  const pass = (it: Item) => {
    const i = items.indexOf(it);
    if (it === shown) openItem(items[i + 1] ?? items[i - 1]);
  };
  /** On the desk the capsule stands beside the next question, so it shows whose answer it takes back. */
  const faceOf = (it: Item) => {
    const { project } = aboutOf(it);
    return wide ? (project ? lookIn(project) : clearLook) : undefined;
  };
  const remove = (it: Item) => () => {
    pass(it);
    later(
      it.id,
      "Deleted",
      () => refuse(c, it),
      () => openItem(it),
      faceOf(it),
    );
  };
  const decide = async (
    it: Item,
    a: ApprovalVm,
    decision: "allow" | "deny",
    scope: "once" | "conversation",
  ) => {
    const [yes, no] = stepWords(a).done;
    const send = () => c.request("approvalResolve", { id: a.id, decision, scope });
    if (a.action !== "pair" || decision === "deny") {
      pass(it);
      later(a.id, decision === "allow" ? yes : no, send, () => openItem(it), faceOf(it));
      return;
    }
    try {
      await stepped(send);
      pass(it);
      toast(yes);
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const ask = (it: Item, from?: AskHead) => (
    <ItemAsk
      it={it}
      {...from}
      onAnswer={(answers) => {
        if (it.kind !== "question") return;
        pass(it);
        const back = () => {
          undoAnswer(it.id);
          openItem(it);
        };
        toast(outcome(it.q, answers), "Undo", back, faceOf(it));
      }}
      decide={(decision, scope = "once") => it.kind === "step" && void decide(it, it.a, decision, scope)}
      onClose={remove(it)}
    />
  );
  return { items, loaded, shown, remove, ask };
}
