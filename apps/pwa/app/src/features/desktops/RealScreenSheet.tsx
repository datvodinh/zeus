import { type MachineVm, stepped } from "@app/client";
import { Icon, Sheet } from "@app/ui";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";

export type Ask = "screen" | "agents";

/** Turning on the real screen, or agents on it, confirms with your passkey (the Apple apps' RealScreenSheet). */
export function RealScreenSheet({ m, ask, onClose }: { m: MachineVm; ask: Ask; onClose: () => void }) {
  const c = useClient();
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const question =
    ask === "screen"
      ? `Turn on the real screen of ${m.name}?`
      : `Let agents use the real screen of ${m.name}?`;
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
    <Sheet title={question} onClose={onClose} detent="partial">
      <div className="col rsheet" data-testid="host-sheet">
        <span className="l2">
          <Icon name={ask === "screen" ? "monitor" : "cursor"} size="l" />
        </span>
        {err && <p className="err">{err}</p>}
        <button
          type="button"
          className="mbtn pri lg"
          onClick={() => void go()}
          disabled={busy}
          data-testid="host-continue"
        >
          Continue with Passkey
        </button>
        <button type="button" className="mbtn lg" onClick={onClose} data-testid="host-cancel">
          Cancel
        </button>
      </div>
    </Sheet>
  );
}
