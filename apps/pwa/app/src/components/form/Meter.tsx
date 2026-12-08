export function Meter({ label, value, pct }: { label: string; value: string; pct: number }) {
  return (
    <div
      className="mcell"
      style={{ flexDirection: "column", alignItems: "stretch", gap: 6, padding: "10px 12px" }}
      data-testid="meter"
    >
      <div className="row">
        <span>{label}</span>
        <span className="sp" />
        <span className="l2">{value}</span>
      </div>
      <div className="pbar">
        <i style={{ width: `${Math.max(0, Math.min(100, pct))}%` }} />
      </div>
    </div>
  );
}
