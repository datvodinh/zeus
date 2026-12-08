import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

export function CodeBlock({
  lines,
  header,
  emphasis,
}: {
  lines: { text: string; kind?: "add" | "del" | "plain" }[];
  header?: ReactNode;
  emphasis?: string;
}) {
  return (
    <div className="code" data-testid="code-block">
      {header && <div className="hd">{header}</div>}
      <div style={{ padding: "8px 0", overflowX: "auto" }}>
        {lines.map((l, i) => (
          <div
            key={i}
            className={cx("ln", l.kind === "add" && "add", l.kind === "del" && "del")}
            style={emphasis && l.text.includes(emphasis) ? { color: "var(--l1)" } : undefined}
          >
            {l.text || " "}
          </div>
        ))}
      </div>
    </div>
  );
}
