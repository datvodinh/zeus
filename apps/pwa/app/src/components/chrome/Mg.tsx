import { Icon, type IconName } from "@app/ui";

export type MgItem = {
  icon?: IconName;
  label: string;
  show?: boolean;
  on?: boolean;
  onClick?: () => void;
  testId?: string;
};

/** A glass toolbar group: icon buttons, or text buttons (show) such as filters. */
export function Mg({ items }: { items: MgItem[] }) {
  return (
    <span className="mg glass">
      {items.map((it) => (
        <button
          type="button"
          key={it.label}
          title={it.label}
          aria-label={it.label}
          aria-pressed={it.on}
          data-testid={it.testId}
          onClick={it.onClick}
          style={it.on === false ? { color: "var(--l2)" } : undefined}
        >
          {it.show || !it.icon ? it.label : <Icon name={it.icon} />}
        </button>
      ))}
    </span>
  );
}
