import { type IconName } from "../../icons.ts";
import { Icon } from "./Icon.tsx";

export function GlassCapsule({
  items,
}: {
  items: { icon: IconName; label: string; onClick?: () => void }[];
}) {
  return (
    <div className="mg glass">
      {items.map((it) => (
        <button type="button" key={it.label} aria-label={it.label} onClick={it.onClick}>
          <Icon name={it.icon} />
        </button>
      ))}
    </div>
  );
}
