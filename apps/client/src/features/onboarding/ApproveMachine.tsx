import { Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { PickCell } from "../../components/form/PickCell.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";

const envs = [
  { value: "dev", label: "Development" },
  { value: "staging", label: "Staging" },
  { value: "prod", label: "Production" },
];

export function ApproveMachine({
  machine,
  onApproved,
  footer = true,
}: {
  machine: { id: string; name: string; os: string; arch: string; harnesses: string[]; env: string };
  onApproved?: (name: string) => void;
  footer?: boolean;
}) {
  const c = useClient();
  const [env, setEnv] = useState(machine.env || "dev");
  const offered = (
    machine.harnesses.length ? machine.harnesses : ["claude-code", "codex", "computer-use"]
  ).filter((h) => h !== "script");
  const [on, setOn] = useState<string[]>(offered.filter((h) => h !== "codex"));
  const [err, setErr] = useState("");
  const decide = async (decision: "approve" | "revoke") => {
    try {
      await c.request("machineDecide", {
        machine: machine.id,
        decision,
        env: decision === "approve" ? env : "",
        harnesses: decision === "approve" ? on : [],
      });
      if (decision === "approve") {
        toast(`${machine.name} is ready`);
        onApproved?.(machine.name);
      }
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return (
    <div className="col" style={{ gap: 14 }} data-testid="approve-machine">
      <span className="col">
        <b style={{ fontSize: 15 }}>{machine.name}</b>
        <span className="l2" style={{ fontSize: 12 }}>
          {[machine.os, machine.arch].filter(Boolean).join(" · ")}
        </span>
      </span>
      <Grp head="Environment">
        {envs.map((e) => (
          <PickCell
            key={e.value}
            label={e.label}
            on={env === e.value}
            onPick={() => setEnv(e.value)}
            testId={`env-${e.value}`}
          />
        ))}
      </Grp>
      <Grp head="Agents to install">
        {offered.map((h) => (
          <MCell
            key={h}
            label={harnessName[h] ?? h}
            right={
              <Toggle
                on={on.includes(h)}
                label={harnessName[h] ?? h}
                onChange={(x) => setOn(x ? [...on, h] : on.filter((y) => y !== h))}
              />
            }
          />
        ))}
      </Grp>
      {err && <p className="err">{err}</p>}
      {footer && (
        <div className="row" style={{ gap: 8 }}>
          <button
            type="button"
            className="mbtn lg dest"
            onClick={() => decide("revoke")}
            data-testid="reject"
          >
            Reject
          </button>
          <span className="sp" />
          <button
            type="button"
            className="mbtn pri lg"
            onClick={() => decide("approve")}
            data-testid="approve-add"
          >
            Approve and Add
          </button>
        </div>
      )}
    </div>
  );
}
