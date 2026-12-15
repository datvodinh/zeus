import { type PointerEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

/** A group's calls on a narrow window: a sheet from the bottom at half height, which a drag up (or its handle)
 * grows to the whole page and a drag down shrinks or closes. */
export function CallsSheet({ onClose, children }: { onClose: () => void; children: ReactNode }) {
  const [large, setLarge] = useState(false);
  const from = useRef<number | null>(null);
  useEffect(() => {
    const key = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  const up = (e: PointerEvent) => {
    const dy = from.current === null ? 0 : e.clientY - from.current;
    from.current = null;
    if (dy < -30) setLarge(true);
    else if (dy > 30 && large) setLarge(false);
    else if (dy > 30) onClose();
  };
  return createPortal(
    <>
      <div className="mdim cdim" onClick={onClose} onKeyDown={() => {}} data-testid="calls-dim" />
      <div
        className={`csheet${large ? " lg" : ""}`}
        role="dialog"
        aria-label="Calls"
        aria-modal="true"
        data-testid="calls-panel"
        data-place="sheet"
      >
        <button
          type="button"
          className="cgrab"
          aria-label={large ? "Make smaller" : "Make larger"}
          onClick={() => setLarge(!large)}
          onPointerDown={(e) => {
            from.current = e.clientY;
          }}
          onPointerUp={up}
          onPointerCancel={() => {
            from.current = null;
          }}
          data-testid="calls-grab"
        >
          <i />
        </button>
        {children}
      </div>
    </>,
    document.querySelector(".app") ?? document.body,
  );
}
