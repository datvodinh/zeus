import { cx } from "@app/ui";
import type { ReactNode } from "react";
import { briefLines } from "../briefFold.ts";
import { Folded } from "./Folded.tsx";

export function Brief({
  mine,
  testId,
  textId,
  moreId,
  children,
}: {
  mine?: boolean;
  testId: string;
  textId: string;
  moreId: string;
  children: ReactNode;
}) {
  return (
    <div className={cx("brief", mine && "mine")} data-testid={testId}>
      <Folded lines={briefLines} testId={textId} moreId={moreId}>
        {children}
      </Folded>
    </div>
  );
}
