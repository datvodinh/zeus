import { navigate } from "../../lib/router.ts";
import { Face } from "../glass/index.ts";

export function You() {
  return (
    <button
      type="button"
      className="glass press ib"
      aria-label="Settings"
      onClick={() => navigate("/settings")}
      data-testid="open-settings"
    >
      <Face size={34} className="seat" />
    </button>
  );
}
