import { type MachineVm, stepped } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";

export type Ask = "screen" | "agents";

const questions: Record<Ask, string> = {
  screen: "Open and control its screen from here?",
  agents: "Let agents use its own screen?",
};

export function RealScreenSheet({ m, ask, onClose }: { m: MachineVm; ask: Ask; onClose: () => void }) {
  const c = useClient();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const go = async () => {
    setBusy(true);
    setErr("");
    try {
      await stepped(() =>
        c.request("machineDecide", {
          machine: m.id,
          decision: "update",
          harnesses: [],
          ...(ask === "screen" ? { hostScreen: true } : { agentsOnHost: true }),
        }),
      );
      onClose();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet
      title={m.name}
      onClose={onClose}
      width={360}
      testId="host-sheet"
      foot={
        <Button main wide onClick={() => void go()} disabled={busy} testId="host-continue">
          Continue with Passkey
        </Button>
      }
    >
      <p className="q asks">{questions[ask]}</p>
      {err && <p className="note red center-text">{err}</p>}
    </Sheet>
  );
}
