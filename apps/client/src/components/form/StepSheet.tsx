import { Icon } from "@app/ui";
import { type ReactNode, useEffect } from "react";

/** The sign-in sheet's shape: one size while its steps change, close (or back) on the left, the title centered, and a foot that never scrolls. */
export function StepSheet({
  title,
  onClose,
  onBack,
  foot,
  children,
  testId,
  noClose,
}: {
  title: string;
  onClose: () => void;
  onBack?: () => void;
  foot: ReactNode;
  children: ReactNode;
  testId?: string;
  /** A sheet with one way out, its own button: no close button, and neither Escape nor a click outside closes it. */
  noClose?: boolean;
}) {
  useEffect(() => {
    const k = (e: globalThis.KeyboardEvent) => e.key === "Escape" && !noClose && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose, noClose]);
  return (
    <>
      <div className="mdim" onClick={onClose} onKeyDown={() => {}} />
      <div
        className="msheet stepsheet"
        role="dialog"
        aria-label={title}
        aria-modal="true"
        data-testid={testId}
      >
        <div className="shead">
          <button
            type="button"
            className="roundbtn"
            style={noClose ? { visibility: "hidden" } : undefined}
            aria-label={onBack ? "Back" : "Close"}
            onClick={onBack ?? onClose}
            data-testid={onBack ? "sheet-back" : "sheet-close"}
          >
            <Icon name={onBack ? "chevL" : "x"} />
          </button>
          <b>{title}</b>
        </div>
        <div className="sbody">{children}</div>
        <div className="sfoot">{foot}</div>
      </div>
    </>
  );
}
