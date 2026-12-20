import { Icon } from "@app/ui";
import { navigate } from "../../lib/router.ts";

export function Back({ to, label = "Back" }: { to: string | (() => void); label?: string }) {
  return (
    <button
      type="button"
      className="gbtn glass back"
      aria-label={label}
      title={label}
      onClick={() => (typeof to === "string" ? navigate(to, false, true) : to())}
    >
      <Icon name="chevL" size="s" />
    </button>
  );
}
