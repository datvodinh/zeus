import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";
import { StatusMark } from "../basics/StatusMark.tsx";
import { CoverArt } from "./CoverArt.tsx";

export function MachineCard({
  name,
  state,
  subtitle,
  screen,
  art,
  selected,
  onClick,
}: {
  name: string;
  state: "work" | "idle" | "off";
  subtitle: string;
  screen?: ReactNode;
  /** The id whose generated art fills the face while there is no screen, as the Apple apps' tiles. */
  art?: string;
  selected?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className={cx("mcard", selected && "sel")}
      onClick={onClick}
      data-testid="machine-card"
      style={{ textAlign: "left" }}
    >
      <div className={cx("face", state === "off" && "off")}>
        {screen ??
          (art ? (
            <CoverArt seed={art} />
          ) : (
            <span className="t-fn l3">{state === "off" ? "Asleep" : "Idle"}</span>
          ))}
      </div>
      <div className="t">
        <StatusMark kind={state === "work" ? "dot" : state === "idle" ? "idle" : "off"} />
        <b>{name}</b>
      </div>
      <small>{subtitle}</small>
    </button>
  );
}
