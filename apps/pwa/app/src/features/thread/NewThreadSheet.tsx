import { Button, Row, Sheet } from "@app/ui";
import { useState } from "react";
import { InputRow } from "../../components/form/InputRow.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { anyMachine, useComputers } from "./useComputers.ts";

const LONGEST = 60;

export function titleOf(goal: string): string {
  const g = goal.trim();
  const first = g.split(/[.\n]/).find((s) => s.length > 0) ?? g;
  return Array.from(first).slice(0, LONGEST).join("");
}

export function NewThreadSheet({ from, onClose }: { from: string; onClose: () => void }) {
  const c = useClient();
  const computers = useComputers();
  const [goal, setGoal] = useState("");
  const [title, setTitle] = useState<string>();
  const [on, setOn] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const start = async () => {
    setBusy(true);
    setErr("");
    try {
      const d = await c.call(
        "threadSpawn",
        {
          fromThread: from,
          goal: goal.trim(),
          title: (title ?? titleOf(goal)).trim(),
          ...(on && { needs: { prefer: [on] } }),
        },
        "threadDetail",
      );
      onClose();
      navigate(`/t/${d.thread?.id ?? ""}`);
    } catch (e) {
      setErr((e as Error).message);
      setBusy(false);
    }
  };
  return (
    <Sheet
      title="New Thread"
      onClose={onClose}
      testId="new-thread-sheet"
      foot={
        <Button main wide disabled={!goal.trim() || busy} onClick={() => void start()} testId="sheet-primary">
          Start
        </Button>
      }
    >
      <textarea
        className="field k-words"
        aria-label="What should it do?"
        placeholder="What should it do?"
        value={goal}
        autoFocus
        onChange={(e) => setGoal(e.target.value)}
        data-testid="new-thread-goal"
      />
      <div className="rows">
        <InputRow
          label="Title"
          value={title ?? titleOf(goal)}
          placeholder="From the words"
          onChange={setTitle}
          testId="new-thread-title"
        />
        <Row
          label="Runs on"
          right={
            <Popup
              label="Runs on"
              value={on}
              onChange={setOn}
              options={[
                { value: "", label: anyMachine },
                ...computers.map((name) => ({ value: name, label: name })),
              ]}
              testId="new-thread-runs-on"
            />
          }
        />
      </div>
      {err && (
        <p className="red" role="alert">
          {err}
        </p>
      )}
    </Sheet>
  );
}
