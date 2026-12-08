/** How many agents are on: "All", "5 of 6" with the digits in mono, or "None". */
export function ApproveCount({ on, of }: { on: number; of: number }) {
  if (on === 0) return <span>None</span>;
  if (on === of) return <span>All</span>;
  return (
    <span>
      <span style={{ fontFamily: "var(--mono)" }}>{on}</span> of{" "}
      <span style={{ fontFamily: "var(--mono)" }}>{of}</span>
    </span>
  );
}
