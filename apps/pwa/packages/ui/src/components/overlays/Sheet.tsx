import { type CSSProperties, type ReactNode, useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { cx } from "../../lib/cx.ts";
import { onTop } from "../../lib/onTop.ts";
import { useDesk } from "../../lib/useDesk.ts";
import { useLeave } from "../../lib/useLeave.ts";
import { Button } from "../basics/Button.tsx";
import { IconButton } from "../basics/IconButton.tsx";
import { useDragDown } from "./useDragDown.ts";

export function Sheet({
  title,
  children,
  onClose,
  onBack,
  foot,
  tall,
  bare,
  noClose,
  answers,
  done,
  width,
  testId,
}: {
  title: string;
  children: ReactNode;
  onClose: () => void;
  onBack?: () => void;
  foot?: ReactNode;
  tall?: boolean;
  bare?: boolean;
  noClose?: boolean;
  answers?: boolean;
  done?: string;
  width?: number;
  testId?: string;
}) {
  const desk = useDesk();
  const dim = useRef<HTMLDivElement>(null);
  const box = useRef<HTMLDivElement>(null);
  useLeave(dim);
  useLeave(box, 420);
  const drag = useDragDown(box, noClose || desk ? undefined : onClose);
  useEffect(() => {
    const key = (e: globalThis.KeyboardEvent) => {
      if (e.key !== "Escape" || noClose || e.defaultPrevented || !onTop(box.current)) return;
      e.preventDefault();
      onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose, noClose]);
  const back = onBack && { label: "Back", act: onBack, testId: "sheet-back" };
  const shut = noClose
    ? undefined
    : { label: done ?? (foot ? "Cancel" : "Done"), act: onClose, testId: "sheet-close" };
  const way = back ?? shut;
  const cancels = way && desk && (back !== undefined || !answers);
  return createPortal(
    <>
      <div
        ref={dim}
        className="dim"
        onClick={noClose ? undefined : onClose}
        aria-hidden="true"
        data-testid="sheet-dim"
      />
      <div
        ref={box}
        className={cx("sheet", tall && "tall")}
        role="dialog"
        aria-label={title}
        aria-modal="true"
        style={width ? ({ "--sheet-w": `${width}px` } as CSSProperties) : undefined}
        data-testid={testId}
      >
        <div className="head" {...drag}>
          {way && !desk && (
            <IconButton
              icon={back ? "chevL" : "x"}
              label={back ? "Back" : "Close"}
              size={back ? 21 : 20}
              onClick={way.act}
              testId={way.testId}
            />
          )}
          {!bare && <b className="t-strong one">{title}</b>}
        </div>
        <div className="sbody">{children}</div>
        {(foot || cancels) && (
          <div className="sfoot">
            {cancels && (
              <Button onClick={way.act} testId={way.testId}>
                {way.label}
              </Button>
            )}
            {foot}
          </div>
        )}
      </div>
    </>,
    document.body,
  );
}
