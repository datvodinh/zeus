import { Icon } from "@app/ui";

export function Check({ on }: { on: boolean }) {
  return (
    <span className="v" style={{ color: "#fff", minWidth: 15 }}>
      {on && <Icon name="check" size="s" />}
    </span>
  );
}
