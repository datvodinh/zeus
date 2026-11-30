import { Icon } from "@app/ui";

export function Popup<T extends string>({
  value,
  options,
  onChange,
  label,
  testId,
}: {
  value: T;
  options: { value: T; label: string; disabled?: boolean }[];
  onChange: (v: T) => void;
  label: string;
  testId?: string;
}) {
  return (
    <span className="popup" style={{ marginLeft: "auto", position: "relative" }}>
      <span style={{ whiteSpace: "nowrap" }}>{options.find((o) => o.value === value)?.label ?? value}</span>
      <select
        aria-label={label}
        value={value}
        onChange={(e) => onChange(e.target.value as T)}
        data-testid={testId}
        style={{ position: "absolute", inset: 0, opacity: 0, width: "100%" }}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value} disabled={o.disabled}>
            {o.label}
          </option>
        ))}
      </select>
      <Icon name="chevD" size="xs" />
    </span>
  );
}
