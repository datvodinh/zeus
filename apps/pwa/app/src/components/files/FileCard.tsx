import { cx } from "@app/ui";
import type { ReactNode } from "react";
import type { HoldProps } from "../menu/useHold.ts";

export interface MadeProps {
  name: string;
  by?: string;
  at?: string;
  art?: ReactNode;
  fresh?: boolean;
  label?: string;
  hold?: HoldProps;
  onClick: () => void;
  testId?: string;
  path?: string;
}

const attrs = ({ hold, onClick, testId, path, label }: MadeProps) => ({
  ...hold,
  type: "button" as const,
  onClick,
  "aria-label": label,
  "data-testid": testId,
  "data-path": path,
});

export function FileCard(p: MadeProps) {
  return (
    <button {...attrs(p)} className={cx("file press", p.fresh && "fresh")}>
      <span className="pv">{p.art}</span>
      <span className="nm t-sub one">{p.name}</span>
      {p.by && <span className="by t-small one">{p.by}</span>}
    </button>
  );
}

export function FileLine(p: MadeProps) {
  return (
    <button {...attrs(p)} className={cx("frow", p.fresh && "fresh")}>
      <span className="pv">{p.art}</span>
      <span className="grow tt">
        <span className="t-strong one">{p.name}</span>
        {p.by && <span className="ts one">{p.by}</span>}
      </span>
      {p.at && <span className="t-small t3 num">{p.at}</span>}
    </button>
  );
}

export function PlainRow({ line, ...p }: MadeProps & { line?: ReactNode }) {
  return (
    <button {...attrs(p)} className={cx("thread rowpress", p.fresh && "fresh")}>
      <span className="w t-strong one">{p.name}</span>
      <span className="r t-sub num">{p.at}</span>
      <span className="w t-sub t2 one">{line ?? p.by}</span>
    </button>
  );
}
