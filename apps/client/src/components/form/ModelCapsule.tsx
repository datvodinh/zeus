import { useEffect, useRef, useState } from "react";
import { useModels } from "../../hooks/useModels.ts";
import { harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { ModelList } from "./ModelList.tsx";
import { Popup } from "./Popup.tsx";

/** The model capsule in the composer (design system 59): it names the model that will answer and opens a popover
 * with the Agent menu and that agent's models. Nothing is saved until a model is picked; the pick saves the agent
 * and the model together. */
export function ModelCapsule({
  harness,
  model,
  agents,
  onPick,
}: {
  harness: string;
  model: string;
  /** The agents the menu offers. */
  agents: string[];
  onPick: (harness: string, model: string) => Promise<unknown>;
}) {
  const [open, setOpen] = useState(false);
  const [agent, setAgent] = useState(harness);
  const box = useRef<HTMLSpanElement>(null);
  const current = useModels(harness);
  useEffect(() => {
    if (!open) return;
    setAgent(harness);
    const away = (e: MouseEvent) => {
      if (box.current && !box.current.contains(e.target as Node)) setOpen(false);
    };
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    window.addEventListener("mousedown", away);
    window.addEventListener("keydown", esc);
    return () => {
      window.removeEventListener("mousedown", away);
      window.removeEventListener("keydown", esc);
    };
  }, [open, harness]);
  const named = model
    ? current.models.find((m) => m.id === model)?.name
    : current.models.find((m) => m.isDefault)?.name;
  const label = named ?? (model || harnessName[harness] || "Model");
  return (
    <span className="mcapbox" ref={box}>
      <button
        type="button"
        className="mcap"
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-label={`Model: ${label}`}
        onClick={() => setOpen(!open)}
        data-testid="model-capsule"
      >
        {label}
      </button>
      {open && (
        <div className="mpop" role="dialog" aria-label="Model" data-testid="model-popover">
          <div className="mpophead">
            <span>Agent</span>
            <Popup
              label="Agent"
              value={agent}
              onChange={setAgent}
              options={agents.map((h) => ({ value: h, label: harnessName[h] ?? h }))}
              testId="model-agent"
            />
          </div>
          <ModelList
            harness={agent}
            selected={agent === harness ? model : undefined}
            onPick={(m) => {
              setOpen(false);
              onPick(agent, m).catch((e: Error) => toast(e.message));
            }}
          />
        </div>
      )}
    </span>
  );
}
