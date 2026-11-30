import { Icon } from "@app/ui";
import type { PairCode } from "../../hooks/usePairCode.ts";

/** Copy Command, then "✓ Copied" for 1.5 s at the same width. */
export function CopyCommand({ pair }: { pair: PairCode }) {
  return (
    <button
      type="button"
      className="mbtn pri lg"
      style={{ width: "100%", opacity: pair.command ? undefined : 0.4 }}
      disabled={!pair.command}
      onClick={pair.copy}
      data-testid="copy-command"
    >
      {pair.copied && <Icon name="check" size="s" />}
      {pair.copied ? "Copied" : "Copy Command"}
    </button>
  );
}
