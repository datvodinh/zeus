import { Icon } from "../basics/Icon.tsx";
import { Dots } from "../basics/Presence.tsx";
import { StatusMark } from "../basics/StatusMark.tsx";
import { LiveScreen } from "../screen/LiveScreen.tsx";

/** One desktop in a computer's Screen grid: its thumbnail, its title and who drives it. Off, it shows a lock while the
 * real screen is not turned on, else the monitor; booting or waiting for a picture, the dots. */
export function DesktopTile({
  title,
  status,
  state,
  active,
  locked,
  src,
  video,
  onClick,
  testId,
}: {
  title: string;
  /** Who drives it: "Claude Code driving", "Nobody · ready", "Off". */
  status: string;
  state: "off" | "booting" | "ready";
  /** Someone drives it now: the live mark instead of the resting one. */
  active?: boolean;
  locked?: boolean;
  src?: string | null;
  video?: MediaStream | null;
  onClick?: () => void;
  testId?: string;
}) {
  const live = state === "ready" && !locked;
  const rest =
    state === "off" || locked ? (
      <Icon name={locked ? "lock" : "monitor"} />
    ) : (
      <Dots small testId="desktop-wait" />
    );
  return (
    <button
      type="button"
      className="mcard"
      onClick={onClick}
      style={{ textAlign: "left" }}
      data-testid={testId ?? "desktop-tile"}
    >
      <div className={state === "off" || locked ? "face off" : "face"} data-testid="desktop-thumb">
        <LiveScreen src={live ? src : null} video={live ? video : null} live={false} placeholder={rest} />
      </div>
      <div className="t">
        <b>{title}</b>
      </div>
      <small className="row" style={{ gap: 6 }}>
        <StatusMark kind={active ? "dot" : "off"} />
        <span data-testid="desktop-status">{status}</span>
      </small>
    </button>
  );
}
