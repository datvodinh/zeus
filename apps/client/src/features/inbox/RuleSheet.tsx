import type { ApprovalVm } from "@app/client";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { rulePattern } from "./words.ts";

const expiries = [
  { value: "7", label: "In 7 days" },
  { value: "30", label: "In 30 days" },
  { value: "90", label: "In 90 days" },
  { value: "0", label: "Never" },
];

export function RuleSheet({
  a,
  onClose,
  onSaved,
}: {
  a: ApprovalVm;
  onClose: () => void;
  onSaved: () => void;
}) {
  const c = useClient();
  const [pattern, setPattern] = useState(
    a.action === "shell" || a.action === "push" ? rulePattern(a.detail) : `${a.detail}`,
  );
  const [harness, setHarness] = useState(a.harness);
  const [env, setEnv] = useState(a.env === "staging" ? "staging" : "dev");
  const [days, setDays] = useState("30");
  const [err, setErr] = useState("");
  return (
    <Sheet title="New Rule" onClose={onClose}>
      <input
        className="field-in mono"
        style={{ height: 40, fontSize: 13, color: "#fff" }}
        aria-label="Pattern"
        value={pattern}
        onChange={(e) => setPattern(e.target.value)}
        data-testid="rule-pattern"
      />
      <Grp>
        <MCell
          label="Agent"
          right={
            <Popup
              label="Agent"
              value={harness}
              onChange={setHarness}
              options={[...new Set([a.harness, "claude-code", "codex", "opencode", "computer-use"])]
                .filter(Boolean)
                .map((h) => ({ value: h, label: harnessName[h] ?? h }))}
            />
          }
        />
        <MCell
          label="Environment"
          right={
            <Popup
              label="Environment"
              value={env}
              onChange={setEnv}
              options={[
                { value: "dev", label: "Dev" },
                { value: "staging", label: "Staging" },
              ]}
            />
          }
        />
        <MCell
          label="Expires"
          right={
            <Popup label="Expires" value={days} onChange={setDays} options={expiries} testId="rule-expires" />
          }
        />
      </Grp>
      {err && <p className="err">{err}</p>}
      <SheetFoot
        onBack={onClose}
        primary="Save and Approve"
        disabled={!pattern.trim()}
        onPrimary={async () => {
          try {
            await c.request("approvalResolve", {
              id: a.id,
              decision: "allow",
              scope: "always",
              rule: {
                id: "",
                pattern: pattern.trim(),
                action: a.action,
                harness,
                env,
                project: a.project,
                expiresMs: days === "0" ? 0n : BigInt(Date.now() + Number(days) * 86400000),
                createdBy: "",
                createdMs: 0n,
              },
            });
            onSaved();
          } catch (e) {
            setErr((e as Error).message);
          }
        }}
      />
    </Sheet>
  );
}
