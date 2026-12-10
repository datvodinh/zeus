import { Icon, type IconName } from "@app/ui";
import { type ReactNode, useEffect, useState } from "react";

/** The Control view's bar: one glass capsule under the picture, or a rail beside it in Full Screen. Its items have no
 * fill of their own; only one that is on (Keyboard while the keys are up) is tinted. */
export function ControlBar({ vertical, children }: { vertical?: boolean; children: ReactNode }) {
  return (
    <div className={vertical ? "cbar glass vert" : "cbar glass"} role="toolbar" data-testid="control-bar">
      {children}
    </div>
  );
}

/** One item of the bar: a glyph, with its words beside it where they fit. */
export function ControlBarItem({
  title,
  icon,
  words,
  on,
  onClick,
  testId,
}: {
  title: string;
  icon: IconName;
  words?: boolean;
  on?: boolean;
  onClick: () => void;
  testId?: string;
}) {
  return (
    <button
      type="button"
      className={on ? "citem on" : "citem"}
      aria-label={title}
      aria-pressed={!!on}
      title={title}
      onClick={onClick}
      data-testid={testId}
    >
      <Icon name={icon} />
      {words && <span>{title}</span>}
    </button>
  );
}

/** The bar's More: Paste and Right Click. */
export function ControlMore({ onPaste, onRightClick }: { onPaste: () => void; onRightClick: () => void }) {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    const t = setTimeout(() => window.addEventListener("click", close), 0);
    return () => {
      clearTimeout(t);
      window.removeEventListener("click", close);
    };
  }, [open]);
  const pick = (f: () => void) => () => {
    setOpen(false);
    f();
  };
  return (
    <span className="cmore">
      <ControlBarItem
        title="More"
        icon="more"
        on={open}
        onClick={() => setOpen(!open)}
        testId="control-more"
      />
      {open && (
        <div className="mmenu" role="menu" data-testid="control-menu">
          <button type="button" role="menuitem" onClick={pick(onPaste)} data-testid="control-paste">
            Paste
          </button>
          <button
            type="button"
            role="menuitem"
            onClick={pick(onRightClick)}
            data-testid="control-right-click"
          >
            Right Click
          </button>
        </div>
      )}
    </span>
  );
}
