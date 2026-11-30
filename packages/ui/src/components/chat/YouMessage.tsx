import type { ReactNode } from "react";

export function YouMessage({ text, quote }: { text: ReactNode; quote?: ReactNode }) {
  return (
    <>
      {quote && <div className="mequote">{quote}</div>}
      <div className="me" data-testid="you-message">
        {text}
      </div>
    </>
  );
}
