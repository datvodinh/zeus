const ABOVE = "M1 14.3C1 6.5 6 1 14.3 1";
const BELOW = "M1 .7C1 8.5 6 14 14.3 14";

/** Where a thread's name stands: above the words that are its own, or below those that started it. */
export type Side = "above" | "below";

export function Curve({ side, goesOn }: { side: Side; goesOn?: boolean }) {
  const d = side === "above" ? ABOVE : BELOW;
  return (
    <svg className="curve" data-side={side} viewBox="0 0 15 15" aria-hidden="true">
      <path d={goesOn ? `${d}M1 .7V13.3` : d} />
    </svg>
  );
}

/** From a curve down to the next one, over whatever stands open between them. */
export function Stem() {
  return (
    <svg className="curve stem" viewBox="0 0 15 1" preserveAspectRatio="none" aria-hidden="true">
      <path d="M1 0V1" />
    </svg>
  );
}
