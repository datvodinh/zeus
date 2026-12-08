import type { ReactNode } from "react";

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="row" style={{ gap: 12, fontSize: 13 }}>
      <span className="l2" style={{ width: 90, textAlign: "right", flex: "none" }}>
        {label}:
      </span>
      {children}
    </label>
  );
}
