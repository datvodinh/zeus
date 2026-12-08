import { Icon } from "@app/ui";

export function SearchField({
  value,
  onChange,
  placeholder = "Search",
  always = false,
}: {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  /** Shown in a narrow place too (the pane), not only in a wide toolbar. */
  always?: boolean;
}) {
  return (
    <label className={always ? "mfield glass" : "mfield glass wide-only"}>
      <Icon name="search" size="s" />
      <input
        aria-label={placeholder}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        style={{ flex: 1, minWidth: 0 }}
      />
    </label>
  );
}
