import { useEffect, useRef, useState } from "react";

export function HoldButton({
  label = "Hold to Approve",
  ms = 900,
  onConfirm,
  disabled,
}: {
  label?: string;
  ms?: number;
  onConfirm: () => void;
  disabled?: boolean;
}) {
  const [p, setP] = useState(0);
  const timer = useRef<number | null>(null);
  const start = useRef(0);
  const stop = () => {
    if (timer.current) cancelAnimationFrame(timer.current);
    timer.current = null;
    setP((x) => (x >= 1 ? x : 0));
  };
  const tick = () => {
    // oxlint-disable-next-line react/purity -- runs in an animation frame, never during render
    const v = Math.min(1, (performance.now() - start.current) / ms);
    setP(v);
    if (v >= 1) {
      timer.current = null;
      onConfirm();
      return;
    }
    timer.current = requestAnimationFrame(tick);
  };
  useEffect(() => () => stop(), []);
  useEffect(() => {
    if (p >= 1) {
      const t = setTimeout(() => setP(0), 1200);
      return () => clearTimeout(t);
    }
  }, [p]);
  return (
    <button
      type="button"
      className="mbtn pri lg hold"
      disabled={disabled}
      data-testid="hold-to-approve"
      onPointerDown={() => {
        if (disabled) return;
        start.current = performance.now();
        timer.current = requestAnimationFrame(tick);
      }}
      onPointerUp={stop}
      onPointerLeave={stop}
      onKeyDown={(e) => {
        if ((e.key === "Enter" || e.key === " ") && !timer.current) {
          start.current = performance.now();
          timer.current = requestAnimationFrame(tick);
        }
      }}
      onKeyUp={stop}
    >
      <span className="f" style={{ width: `${p * 100}%` }} />
      <span style={{ position: "relative" }}>{p > 0 && p < 1 ? "Keep Holding" : label}</span>
    </button>
  );
}
