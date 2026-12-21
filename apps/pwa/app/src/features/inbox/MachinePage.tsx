import { type QuestionVm, stepped } from "@app/client";
import { useEffect, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import {
  ALLOW_ONCE,
  ALWAYS_ALLOW,
  DONT_ALLOW,
  machineSaid,
  systemName,
} from "../../feed/question/answers.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useWide } from "../../hooks/useWide.ts";
import { age } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { approveWithUndo } from "./held.ts";
import { ItemHead } from "./ItemHead.tsx";

const answers = [
  { choice: ALLOW_ONCE, label: "Allow Once", cls: "mbtn pri", testId: "machine-once" },
  { choice: ALWAYS_ALLOW, label: "Always Allow", cls: "mbtn", testId: "machine-always" },
  { choice: DONT_ALLOW, label: "Don't Allow", cls: "mbtn dest", testId: "machine-deny" },
];

/** A project asks to use a machine (design system 72): what it is, then Allow Once, Always Allow or Don't Allow.
 * Several machines are answered one at a time, and the answers go together after the last. */
export function MachinePage({ q, onDone }: { q: QuestionVm; onDone: () => void }) {
  const c = useClient();
  const wide = useWide();
  const now = useNow(30000);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [picked, setPicked] = useState<number[]>([]);
  const [err, setErr] = useState("");
  const step = Math.min(picked.length, q.machines.length - 1);
  const m = q.machines[step];
  const online = fleet.machines.find((x) => x.id === m?.id)?.online ?? false;

  const answer = async (choice: number) => {
    const all = [...picked, choice];
    setErr("");
    if (all.length < q.machines.length) {
      setPicked(all);
      return;
    }
    const send = () =>
      c.request("questionAnswer", {
        id: q.id,
        answers: all.map((i) => ({ chosen: [i], text: "" })),
        from: "inbox",
      });
    const said = all.length > 1 ? "Answered" : machineSaid(choice);
    if (!all.includes(ALWAYS_ALLOW)) {
      approveWithUndo([q.id], send, said);
      onDone();
      return;
    }
    // Always Allow is confirmed with the passkey, and that prompt is the confirmation: no undo hold.
    try {
      await stepped(send);
      toast(said);
      onDone();
    } catch (e) {
      setPicked([]);
      setErr((e as Error).message);
    }
  };

  // oxlint-disable-next-line react-hooks/exhaustive-deps -- answer reads the picks of this render
  useEffect(() => {
    if (!wide) return;
    const key = (e: KeyboardEvent) => {
      const typing =
        e.target instanceof HTMLElement && e.target.closest("input, textarea, [contenteditable]");
      if (typing || e.metaKey || e.ctrlKey || e.altKey) return;
      const a = answers[["1", "2", "3"].indexOf(e.key)];
      if (a) void answer(a.choice);
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });

  if (!m) return null;
  return (
    <div className="iitem" data-testid="machine-page">
      <ItemHead
        project=""
        projectName={q.projectName}
        from={q.from === "coordinator" ? "Coordinator" : q.threadTitle}
        age={age(q.createdMs, now)}
        title={`Let ${q.projectName} use ${m.name}?`}
      />
      <p className="iwhat">Its agents will run commands and change files there.</p>
      <Grp>
        <MCell label="Machine" value={m.name} />
        {m.os && <MCell label="System" value={systemName(m.os)} />}
        <MCell label="Status" value={online ? "Online" : "Offline"} testId="machine-status" />
        {q.thread && (
          <MCell
            label="For"
            right={
              <button
                type="button"
                className="v"
                style={{ color: "var(--l1)" }}
                onClick={() => navigate(`/t/${q.thread}`)}
                data-testid="machine-thread"
              >
                {q.threadTitle}
              </button>
            }
          />
        )}
      </Grp>
      {err && (
        <p className="err" style={{ textAlign: "center", marginTop: 14 }} data-testid="machine-error">
          {err}
        </p>
      )}
      <div className="ibtns-w">
        {q.machines.length > 1 && (
          <span className="istep" data-testid="machine-step">
            {step + 1} of {q.machines.length}
          </span>
        )}
        <div className="ibtns three">
          {answers.map((a, i) => (
            <button
              type="button"
              key={a.choice}
              className={a.cls}
              onClick={() => void answer(a.choice)}
              data-testid={a.testId}
            >
              {a.label}
              {wide && <kbd className="ikey">{i + 1}</kbd>}
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
