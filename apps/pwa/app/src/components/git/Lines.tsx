import { cx } from "@app/ui";
import type { HTMLAttributes } from "react";
import type { Line } from "../../lib/git.ts";

type Attrs = HTMLAttributes<HTMLDivElement> & {
  "data-testid"?: string;
  "data-line"?: number;
  "data-held"?: boolean;
};

export function Lines({
  lines,
  plain,
  attrs,
}: {
  lines: Line[];
  plain?: boolean;
  attrs?: (l: Line, i: number) => Attrs | undefined;
}) {
  return (
    <div className={cx("lines-of", plain && "plain")}>
      {lines.map((l, i) =>
        l.kind === "hunk" ? (
          (i > 0 || l.text) && (
            <div key={i} className="hunk">
              {l.text}
            </div>
          )
        ) : (
          <div key={i} {...attrs?.(l, i)} className={cx("cl", l.kind !== "same" && l.kind)}>
            {!plain && <i>{l.new || l.old || ""}</i>}
            <span>{l.text || " "}</span>
          </div>
        ),
      )}
    </div>
  );
}
