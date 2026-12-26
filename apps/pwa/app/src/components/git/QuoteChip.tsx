import type { QuoteVm } from "@app/client";
import { splitPath } from "../../lib/git.ts";
import { quoteLines } from "../../lib/quotes.ts";

export const quoteWords = (q: QuoteVm) =>
  `${splitPath(q.path).name} ${q.startLine === q.endLine ? "line" : "lines"} ${quoteLines(q)}`;

export function QuoteChip({ quote }: { quote: QuoteVm }) {
  return (
    <p className="about" title={quote.path} data-testid="quote-chip">
      {quoteWords(quote)}
    </p>
  );
}
