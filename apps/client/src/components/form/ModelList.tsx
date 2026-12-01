import { Icon } from "@app/ui";
import { useModels } from "../../hooks/useModels.ts";
import { harnessName } from "../../lib/names.ts";

/** An agent's models as rows (design system 38 and 59): Default first, then what its CLI lists, with a check on the
 * choice. `selected` is undefined while the list is of another agent than the one in use. */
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
      <p className="mpopnote" data-testid="models-error">
        {l.error === "offline" ? `No computer is online to ask ${name}` : l.error}{" "}
        <button type="button" className="link" onClick={l.retry} data-testid="models-retry">
          Retry
        </button>
      </p>
    );
  if (l.loading)
    return (
      <p className="mpopnote" data-testid="models-loading">
        Getting models from {name}
      </p>
    );
  const def = l.models.find((m) => m.isDefault);
  const rows = [
    { id: "", name: "Default", note: def ? `${def.name}. ${name} chooses.` : `${name} chooses.` },
    ...l.models
      .filter((m) => !m.hidden && m.id !== "default")
      .map((m) => ({
        id: m.id,
        name: harness === "opencode" && m.provider ? `${m.provider} \u00b7 ${m.name}` : m.name,
        note: m.description,
      })),
  ];
  return (
    <ul className="mpoplist" data-testid="model-list">
      {rows.map((r) => (
        <li key={r.id}>
          <button
            type="button"
            aria-pressed={r.id === selected}
            onClick={() => onPick(r.id)}
            data-testid="model-option"
            data-model={r.id || "default"}
          >
            <span>
              <b>{r.name}</b>
              {r.note && <small>{r.note}</small>}
            </span>
            {r.id === selected && <Icon name="check" size="s" />}
          </button>
        </li>
      ))}
    </ul>
  );
}
