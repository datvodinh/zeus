import { Icon } from "@app/ui";
import { type ReactNode, useEffect } from "react";
import { useWideWindow } from "../../hooks/useWide.ts";

/** The sign-in sheet's shape: one size while its steps change, close (or back) on the left, the title centered, and
 * a foot that never scrolls. On the desk it is a dialog (design system 03, Dialogs): the title leads, and Cancel
 * sits in the foot beside the main button in place of the round close. */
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
  const desk = useWideWindow();
  const cancel = desk && !noClose && !onBack;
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
          {!cancel && (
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
          )}
          <b>{title}</b>
        </div>
        <div className="sbody">{children}</div>
        <div className="sfoot">
          {cancel && (
            <button type="button" className="mbtn lg" onClick={onClose} data-testid="sheet-close">
              Cancel
            </button>
          )}
          {foot}
        </div>
      </div>
    </>
  );
}
