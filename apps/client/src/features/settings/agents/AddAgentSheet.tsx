import type { Agent } from "@app/protocol";
import { Sheet, Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../../components/form/Grp.tsx";
import { MCell } from "../../../components/form/MCell.tsx";
import { ModelPopup } from "../../../components/form/ModelPopup.tsx";
import { PickCell } from "../../../components/form/PickCell.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { SheetFoot } from "../../../components/form/SheetFoot.tsx";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { harnessName } from "../../../lib/names.ts";
import { harnessList } from "./agents.ts";
import { SignedInOn } from "./SignedInOn.tsx";

/** Add an Agent: harness, model and where it is signed in, defaults. */
export function AddAgentSheet({ onClose, onSaved }: { onClose: () => void; onSaved: (a: Agent) => void }) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [step, setStep] = useState(0);
  const [harness, setHarness] = useState("opencode");
  const [model, setModel] = useState("");
  const [machines, setMachines] = useState<string[]>([]);
  const [auto, setAuto] = useState({ autoTests: true, autoEdits: true, autoPackages: false });
  const [max, setMax] = useState(2);
  const [err, setErr] = useState("");
  const approved = fleet.machines.filter((m) => m.status === "approved");
  const save = async () => {
    try {
      const r = await c.call(
        "agentSet",
        {
          agent: {
            id: "",
            harness,
            model,
            machines: machines.length === approved.length ? [] : machines,
            maxParallel: max,
            ...auto,
          },
        },
        "agents",
      );
      const a = r.agents.at(-1);
      if (a) onSaved(a);
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  return (
    <Sheet title="Add an Agent" onClose={onClose} steps={{ count: 3, current: step }}>
      <div className="col" style={{ gap: 14 }} data-testid="add-agent-sheet">
        {step === 0 && (
          <Grp head="Harness">
            {harnessList.map((h) => (
              <PickCell
                key={h}
                label={harnessName[h] ?? h}
                on={harness === h}
                onPick={() => {
                  setHarness(h);
                  setModel("");
                }}
                testId={`harness-${h}`}
              />
            ))}
          </Grp>
        )}
        {step === 1 && (
          <>
            <Grp head="Model">
              <MCell
                label="Model"
                right={<ModelPopup harness={harness} value={model} onChange={setModel} />}
              />
            </Grp>
            <Grp head="Signed in">
              <SignedInOn harness={harness} />
            </Grp>
          </>
        )}
        {step === 2 && (
          <>
            <div className="grid2">
              <Grp head="Can run on">
                {approved.map((m) => (
                  <MCell
                    key={m.id}
                    label={m.name}
                    right={
                      <Toggle
                        on={machines.includes(m.name)}
                        label={m.name}
                        onChange={(on) =>
                          setMachines(on ? [...machines, m.name] : machines.filter((x) => x !== m.name))
                        }
                      />
                    }
                  />
                ))}
              </Grp>
              <Grp head="Without asking, on Dev">
                <MCell
                  label="Run tests and linters"
                  right={
                    <Toggle
                      on={auto.autoTests}
                      label="Run tests and linters"
                      onChange={(v) => setAuto({ ...auto, autoTests: v })}
                    />
                  }
                />
                <MCell
                  label="Edit files, open PRs"
                  right={
                    <Toggle
                      on={auto.autoEdits}
                      label="Edit files, open PRs"
                      onChange={(v) => setAuto({ ...auto, autoEdits: v })}
                    />
                  }
                />
                <MCell
                  label="Install packages"
                  right={
                    <Toggle
                      on={auto.autoPackages}
                      label="Install packages"
                      onChange={(v) => setAuto({ ...auto, autoPackages: v })}
                    />
                  }
                />
              </Grp>
            </div>
            <Grp>
              <MCell
                label="Threads at once"
                right={
                  <Popup
                    label="Threads at once"
                    value={String(max)}
                    onChange={(v) => setMax(Number(v))}
                    options={["1", "2", "3", "4", "5"].map((n) => ({ value: n, label: n }))}
                  />
                }
              />
            </Grp>
          </>
        )}
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back={step ? "Back" : "Cancel"}
          onBack={() => (step ? setStep(step - 1) : onClose())}
          primary={step === 2 ? "Add Agent" : "Continue"}
          onPrimary={() => {
            if (step === 1 && !machines.length) setMachines(approved.map((m) => m.name));
            if (step === 2) void save();
            else setStep(step + 1);
          }}
        />
      </div>
    </Sheet>
  );
}
