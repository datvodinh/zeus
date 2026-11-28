import { type ReactNode, useEffect } from "react";
import { cx } from "../../lib/cx.ts";
import { StepDots } from "../basics/StepDots.tsx";

export function Sheet({
  title,
  children,
  onClose,
  steps,
  detent = "large",
}: {
  title: string;
  children: ReactNode;
  onClose: () => void;
  steps?: { count: number; current: number };
  detent?: "partial" | "large";
}) {
  useEffect(() => {
    const k = (e: globalThis.KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  return (
    <>
      {/* biome-ignore lint/a11y/noStaticElementInteractions: backdrop closes the sheet */}
      <div className="mdim" onClick={onClose} onKeyDown={() => {}} />
      <div
        className={cx("msheet", detent === "partial" && "part")}
        role="dialog"
        aria-label={title}
        aria-modal="true"
      >
        <div className="row">
          <b className="t-hl" style={{ fontSize: 15 }}>
            {title}
          </b>
          <span className="sp" />
          {steps && <StepDots count={steps.count} current={steps.current} />}
        </div>
        {children}
      </div>
    </>
  );
}
