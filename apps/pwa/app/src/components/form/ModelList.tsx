import { useModels } from "../../hooks/useModels.ts";
import { harnessName } from "../../lib/names.ts";
import { PickRow } from "./PickRow.tsx";

export function ModelList({
  harness,
  selected,
  onPick,
}: {
  harness: string;
  selected: string | undefined;
  onPick: (model: string) => void;
}) {
  const l = useModels(harness);
  const name = harnessName[harness] ?? harness;
  if (l.error && !l.models.length)
    return (
      <p className="note" data-testid="models-error">
        {l.error === "offline" ? `No machine is online to ask ${name}` : l.error}{" "}
        <button type="button" className="link" onClick={l.retry} data-testid="models-retry">
          Retry
        </button>
      </p>
    );
  if (l.loading)
    return (
      <p className="note" data-testid="models-loading">
        Getting models from {name}
      </p>
    );
  const def = l.models.find((m) => m.isDefault);
  const rows = [
    { id: "", name: "Default", note: (def?.id === "default" ? def.description : def?.name) ?? "" },
    ...l.models
      .filter((m) => !m.hidden && m.id !== "default")
      .map((m) => ({
        id: m.id,
        name: harness === "opencode" && m.provider ? `${m.provider} · ${m.name}` : m.name,
        note: m.description,
      })),
  ];
  return (
    <div className="rows" role="radiogroup" aria-label="Model" data-testid="model-list">
      {rows.map((r) => (
        <PickRow
          key={r.id}
          label={r.name}
          sub={r.note}
          on={r.id === selected}
          onPick={() => onPick(r.id)}
          model={r.id || "default"}
          testId="model-option"
        />
      ))}
    </div>
  );
}
