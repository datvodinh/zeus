import { Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";

/** The goal's first sentence, cut to 60 characters, as the broker would name it. */
export function titleOf(goal: string): string {
  const g = goal.trim();
  const first = g.split(/[.\n]/).find((s) => s.length > 0) ?? g;
  return Array.from(first).slice(0, 60).join("");
}

/** New Thread from a thread's menu (the Apple apps' NewThreadSheet): a goal, a title filled from it until edited, and
 * where it runs. The new thread is ordinary, with this one's goal and latest summary as context; Start opens it. */
export function NewThreadSheet({ from, onClose }: { from: string; onClose: () => void }) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [goal, setGoal] = useState("");
  const [title, setTitle] = useState("");
  const [edited, setEdited] = useState(false);
  const [runsOn, setRunsOn] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const computers = fleet.machines.filter((m) => m.status === "approved" && m.role === "computer");
  const start = async () => {
    setBusy(true);
    setErr("");
    try {
      const d = await c.call(
        "threadSpawn",
        {
          fromThread: from,
          goal: goal.trim(),
          title: title.trim(),
          ...(runsOn && { needs: { prefer: [runsOn] } }),
        },
        "threadDetail",
      );
      onClose();
      navigate(`/t/${d.thread?.id ?? ""}`);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title="New Thread" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="new-thread-sheet">
        <div className="mgrp col" style={{ padding: "14px 16px 12px" }}>
          <textarea
            className="field-in"
            aria-label="What should it do?"
            placeholder="What should it do?"
            rows={3}
            value={goal}
            onChange={(e) => {
              setGoal(e.target.value);
              if (!edited) setTitle(titleOf(e.target.value));
            }}
            // biome-ignore lint/a11y/noAutofocus: the sheet opens to write the goal, as on the iPhone and the Mac
            autoFocus
            data-testid="new-thread-goal"
          />
        </div>
        <Grp>
          <MCell
            label="Title"
            right={
              <input
                className="field-in"
                style={{ textAlign: "right" }}
                aria-label="Title"
                value={title}
                onChange={(e) => {
                  setTitle(e.target.value);
                  setEdited(true);
                }}
                data-testid="new-thread-title"
              />
            }
          />
          <MCell
            label="Runs on"
            right={
              <Popup
                label="Runs on"
                value={runsOn}
                onChange={setRunsOn}
                options={[
                  { value: "", label: "Coordinator picks" },
                  ...computers.map((m) => ({ value: m.name, label: m.name })),
                ]}
                testId="new-thread-runs-on"
              />
            }
          />
        </Grp>
        {err && <p className="err">{err}</p>}
        <SheetFoot onBack={onClose} primary="Start" disabled={!goal.trim()} busy={busy} onPrimary={start} />
      </div>
    </Sheet>
  );
}
