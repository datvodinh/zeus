import type { ThreadView } from "@app/client";
import { LiveScreen } from "@app/ui";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { machineOf } from "./plan.ts";

export function HeroPicture({ tv, onOpen }: { tv: ThreadView; onOpen: () => void }) {
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  if (!sc) return null;
  const on = machineOf(tv);
  return (
    <div className="turn" data-testid="screen-strip">
      <button
        type="button"
        className="hero-pic press"
        aria-label={["Open the screen", on && `of ${on}`].filter(Boolean).join(" ")}
        onClick={onOpen}
        data-testid="screen-open"
      >
        <LiveScreen src={frame?.url} placeholder={<span className="t-sub">Starting the screen</span>} />
      </button>
    </div>
  );
}
