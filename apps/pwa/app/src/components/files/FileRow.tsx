import { cx, KindIcon, type KindName } from "@app/ui";
import type { ReactNode } from "react";
import type { HoldProps } from "../menu/useHold.ts";
import { Cut } from "./Cut.tsx";

interface FileRowProps {
  icon: KindName;
  name: string;
  line?: ReactNode;
  at?: string;
  fresh?: boolean;
  label?: string;
  hold?: HoldProps;
  onClick: () => void;
  testId?: string;
  path?: string;
}

export function FileRow({ icon, name, line, at, fresh, label, hold, onClick, testId, path }: FileRowProps) {
  return (
    <button
      {...hold}
      type="button"
      className={cx("thread led rowpress", fresh && "fresh")}
      aria-label={label}
      onClick={onClick}
      data-testid={testId}
      data-path={path}
    >
      <KindIcon name={icon} className="front" />
      <span className="w t-strong">
        <Cut words={name} />
      </span>
      {at && <span className="r t-sub num">{at}</span>}
      {line && <span className="w t-sub t2 one">{line}</span>}
    </button>
  );
}
