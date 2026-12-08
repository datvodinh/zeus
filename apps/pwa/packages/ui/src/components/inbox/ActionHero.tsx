export function ActionHero({
  label,
  amount,
  command,
  what,
  meta,
}: {
  label: string;
  amount?: string;
  command?: string;
  what: string;
  meta: string;
}) {
  return (
    <div className="ihero" data-testid="action-hero">
      <span className="lab">{label}</span>
      {amount && <span className="amt">{amount}</span>}
      {command && <span className="cmd mono">{command}</span>}
      {what && <span className="what">{what}</span>}
      <span className="meta">{meta}</span>
    </div>
  );
}

/** Press and hold to approve; progress fills over `ms`, then onConfirm runs (the passkey prompt follows). */
