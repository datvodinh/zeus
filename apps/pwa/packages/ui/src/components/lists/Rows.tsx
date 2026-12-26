import type { ReactNode } from "react";

export function Rows({
  head,
  note,
  children,
  testId,
}: {
  head?: ReactNode;
  note?: ReactNode;
  children: ReactNode;
  testId?: string;
}) {
  return (
    <section className="rowset" data-testid={testId}>
      {head && <h2 className="sec">{head}</h2>}
      <div className="rows">{children}</div>
      {note && <p className="note">{note}</p>}
    </section>
  );
}
