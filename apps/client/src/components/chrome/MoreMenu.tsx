import { useEffect, useState } from "react";
import { Mg } from "./Mg.tsx";

/** The "…" menu: a glass button that opens a short list of actions under it. */
export function MoreMenu({
  items,
  testId,
}: {
  items: { label: string; onClick: () => void; testId?: string }[];
  testId?: string;
}) {
  const [open, setOpen] = useState(false);
  const [hover, setHover] = useState(-1);
  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    const t = setTimeout(() => window.addEventListener("click", close), 0);
    return () => {
      clearTimeout(t);
      window.removeEventListener("click", close);
    };
  }, [open]);
  return (
    <span style={{ position: "relative" }}>
      <Mg items={[{ icon: "more", label: "More", on: open, onClick: () => setOpen(!open), testId }]} />
      {open && (
        <div
          className="mmenu"
          role="menu"
          style={{ right: 0, top: "calc(100% + 6px)" }}
          data-testid="more-menu"
        >
          {items.map((it, i) => (
            <div
              key={it.label}
              role="menuitem"
              tabIndex={-1}
              className={hover === i ? "on" : undefined}
              onMouseEnter={() => setHover(i)}
              onMouseLeave={() => setHover(-1)}
              onClick={() => {
                setOpen(false);
                it.onClick();
              }}
              data-testid={it.testId}
            >
              {it.label}
            </div>
          ))}
        </div>
      )}
    </span>
  );
}
