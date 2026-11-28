import { type ReactNode } from "react";

export function ScheduleDetail({ children }: { children: ReactNode }) {
  return (
    <div className="col" style={{ gap: 18 }}>
      {children}
    </div>
  );
}
