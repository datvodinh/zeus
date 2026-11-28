export function LeaseBar({ remaining, label }: { remaining: number; label: string }) {
  return (
    <div className="col" style={{ gap: 6 }}>
      <span className="t-fn l2">{label}</span>
      <div className="pbar">
        <i style={{ width: `${Math.max(0, Math.min(1, remaining)) * 100}%` }} />
      </div>
    </div>
  );
}
