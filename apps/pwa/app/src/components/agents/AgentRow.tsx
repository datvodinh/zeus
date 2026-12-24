import { cx } from "@app/ui";
import type { ReactNode } from "react";
import { AgentMark } from "./AgentMark.tsx";

export function AgentRow({
  harness,
  name,
  line,
  signIn,
  right,
  onClick,
  testId,
}: {
  harness: string;
  name: ReactNode;
  line?: ReactNode;
  signIn?: boolean;
  right?: ReactNode;
  onClick?: () => void;
  testId?: string;
}) {
  const body = (
    <>
      <span className="mk">
        <AgentMark harness={harness} />
      </span>
      <span className="grow">
        <span className="t-strong one block">{name}</span>
        {line && <span className="t-sub t2 one block">{line}</span>}
      </span>
      {signIn ? <span className="btn s">Sign In</span> : right}
    </>
  );
  const props = { className: cx("agent", onClick && "rowpress"), "data-testid": testId };
  return onClick ? (
    <button type="button" {...props} onClick={onClick}>
      {body}
    </button>
  ) : (
    <div {...props}>{body}</div>
  );
}
