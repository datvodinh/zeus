import { useModels } from "../../hooks/useModels.ts";
import { Popup } from "./Popup.tsx";

/** A model picker filled from the harness's own CLI list (models.list): "Default" first, then the CLI's models,
 * updated in place; while nothing is listed yet it says so, and a failed list offers Retry. */
export function ModelPopup({
  harness,
  value,
  onChange,
  label = "Model",
  testId,
  withDefault = true,
}: {
  harness: string;
  value: string;
  onChange: (v: string) => void;
  label?: string;
  testId?: string;
  /** Offer "Default" (the CLI's own pick) where none is listed; a running thread only moves to a listed model. */
  withDefault?: boolean;
}) {
  const l = useModels(harness);
  if (l.error && !l.models.length)
    return (
      <span className="row" style={{ marginLeft: "auto", gap: 8 }} data-testid="models-error">
        <small>{l.error === "offline" ? "No computer online to list models" : l.error}</small>
        <button type="button" className="link" onClick={l.retry} data-testid="models-retry">
          Retry
        </button>
      </span>
    );
  if (l.loading)
    return (
      <span className="v" style={{ marginLeft: "auto" }} data-testid="models-loading">
        Loading models…
      </span>
    );
  const listed = l.models.filter((m) => !m.hidden || m.id === value);
  const options = listed.map((m) => ({
    value: m.id,
    label: harness === "opencode" && m.provider ? `${m.provider} · ${m.name}` : m.name,
  }));
  if ((withDefault || !value) && !l.models.some((m) => m.id === "default"))
    options.unshift({ value: "", label: "Default" });
  if (value && !l.models.some((m) => m.id === value)) options.push({ value, label: value });
  const shown = !value && l.models.some((m) => m.id === "default") ? "default" : value;
  return <Popup label={label} value={shown} onChange={onChange} options={options} testId={testId} />;
}
