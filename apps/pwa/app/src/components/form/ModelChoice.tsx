import { Row, Rows, Sheet } from "@app/ui";
import { useRef, useState } from "react";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useModels } from "../../hooks/useModels.ts";
import { harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { Popover } from "../overlays/Popover.tsx";
import { ModelList } from "./ModelList.tsx";
import { Pill } from "./Pill.tsx";
import { Popup } from "./Popup.tsx";

export interface ModelPick {
  harness: string;
  model: string;
  agents: string[];
  onPick: (harness: string, model: string) => Promise<unknown>;
}

export function useModelLabel({ harness, model }: Pick<ModelPick, "harness" | "model">): string {
  const current = useModels(harness);
  const named = model
    ? current.models.find((m) => m.id === model)?.name
    : current.models.find((m) => m.isDefault)?.name;
  return harness ? (named ?? (model || harnessName[harness] || "Model")) : "Automatic";
}

export function ModelCapsule(pick: ModelPick) {
  const label = useModelLabel(pick);
  const [from, setFrom] = useState<HTMLElement | null>(null);
  const pill = useRef<HTMLButtonElement>(null);
  return (
    <>
      <Pill
        ref={pill}
        label={`Model: ${label}`}
        open={!!from}
        onClick={() => setFrom(from ? null : pill.current)}
        testId="model-capsule"
      >
        {label}
      </Pill>
      {from && <ModelChoice {...pick} from={from} onClose={() => setFrom(null)} />}
    </>
  );
}

export function ModelChoice({
  harness,
  model,
  agents,
  onPick,
  from,
  onClose,
}: ModelPick & { from?: HTMLElement | null; onClose: () => void }) {
  const wide = useWideWindow();
  const [agent, setAgent] = useState(harness || (agents[0] ?? ""));
  const body = (
    <>
      <Rows>
        <Row
          label="Agent"
          right={
            <Popup
              label="Agent"
              value={agent}
              onChange={setAgent}
              options={agents.map((h) => ({ value: h, label: harnessName[h] ?? h }))}
              testId="model-agent"
            />
          }
        />
      </Rows>
      <ModelList
        harness={agent}
        selected={agent === harness ? model : undefined}
        onPick={(m) => {
          onClose();
          onPick(agent, m).catch((e: Error) => toast(e.message));
        }}
      />
    </>
  );
  if (wide && from)
    return (
      <Popover from={from} label="Model" onClose={onClose} width={280} testId="model-popover">
        {body}
      </Popover>
    );
  return (
    <Sheet title="Model" onClose={onClose} testId="model-popover">
      {body}
    </Sheet>
  );
}
