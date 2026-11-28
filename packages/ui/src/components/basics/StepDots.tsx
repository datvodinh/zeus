import { cx } from "../../lib/cx.ts";

export function StepDots({ count, current }: { count: number; current: number }) {
  return (
    <div className="mstep" aria-label={`Step ${current + 1} of ${count}`}>
      {Array.from({ length: count }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed positions
        <i key={i} className={cx(i <= current && "on")} />
      ))}
    </div>
  );
}
