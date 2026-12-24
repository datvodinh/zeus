import type { ReactNode } from "react";

export function QuietLine({ text }: { text: ReactNode }) {
  return (
    <p className="quietline" data-testid="quiet-line">
      {text}
    </p>
  );
}
