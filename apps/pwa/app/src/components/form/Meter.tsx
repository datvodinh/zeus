export function Meter({ label, value, pct }: { label: string; value: string; pct: number }) {
  return (
    <div className="meter" data-testid="meter">
      <span className="grow">{label}</span>
      <span className="val num">{value}</span>
      <span className="meter-line">
        <b style={{ width: `${Math.max(0, Math.min(100, pct))}%` }} />
      </span>
    </div>
  );
}
