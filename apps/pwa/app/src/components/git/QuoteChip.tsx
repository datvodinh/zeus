import type { QuoteVm } from "@app/client";
import { Icon } from "@app/ui";
import { splitPath } from "../../lib/git.ts";
import { quoteLines } from "../../lib/quotes.ts";

/** The file and lines a message is about. */
export function QuoteChip({ quote, onDrop }: { quote: QuoteVm; onDrop?: () => void }) {
  return (
    <span className="qchip" title={quote.path} data-testid="quote-chip">
      {splitPath(quote.path).name}
      <i className="mono">{quoteLines(quote)}</i>
      {onDrop && (
        <button type="button" aria-label="Remove the lines" onClick={onDrop} data-testid="quote-drop">
          <Icon name="x" size="xs" />
        </button>
      )}
    </span>
  );
}
