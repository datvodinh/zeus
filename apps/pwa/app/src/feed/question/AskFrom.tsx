import type { Look } from "@app/ui";
import type { ReactNode } from "react";
import { Face } from "../../components/glass/index.ts";

export function AskFrom({
  look,
  who,
  at,
  step,
}: {
  look?: Look;
  who?: ReactNode;
  at?: ReactNode;
  step?: [number, number];
}) {
  if (!who && !at && !step) return null;
  return (
    <div className="from">
      {look && <Face look={look} />}
      <span className="one grow">{who}</span>
      {step && (
        <span className="num t3" data-testid="question-step">
          {step[0]} of {step[1]}
        </span>
      )}
      {at && <span className="num t3">{at}</span>}
    </div>
  );
}
