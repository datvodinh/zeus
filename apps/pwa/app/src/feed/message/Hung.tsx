import { cx } from "@app/ui";
import { type ReactNode, useState } from "react";
import type { At } from "../at.ts";
import type { Line } from "../hang.ts";
import { Lines } from "./Lines.tsx";

const none: Line[] = [];

interface HungProps {
  at: At;
  lines?: Line[];
  /** The message over them, by its id. */
  words?: string;
  children?: ReactNode;
}

/** The coordinator's words with what hangs under them. A part that comes later than the row fades in by itself. */
export function Hung({ at, lines = none, words = "", children }: HungProps) {
  const [first] = useState<ReadonlySet<string>>(() => new Set([words, ...lines.map((l) => l.id)]));
  const late = (id: string) => at.isNew(id) && !first.has(id);
  return (
    <>
      {words && (
        <div key="words" className={cx("turn", late(words) && "new")}>
          {children}
        </div>
      )}
      {lines.length > 0 && <Lines key="lines" lines={lines} at={at} alone={!words} late={late} />}
    </>
  );
}
