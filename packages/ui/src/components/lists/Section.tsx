import { type ReactNode } from "react";

export function Section({
  header,
  children,
  footer,
}: {
  header?: string;
  children: ReactNode;
  footer?: string;
}) {
  return (
    <section className="sec">
      {header && <h2 className="sh">{header}</h2>}
      <div className="grp">{children}</div>
      {footer && <p className="sf">{footer}</p>}
    </section>
  );
}
