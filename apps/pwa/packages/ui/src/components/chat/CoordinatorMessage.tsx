import type { ReactNode } from "react";

export function CoordinatorMessage({
  time,
  text,
  children,
  who = "Coordinator",
}: {
  time: string;
  text: ReactNode;
  children?: ReactNode;
  who?: string;
}) {
  return (
    <div className="col" style={{ gap: 8 }} data-testid="coordinator-message">
      <div className="who">
        <b>{who}</b> {time}
      </div>
      {text && <div className="ctext">{text}</div>}
      {children}
    </div>
  );
}
