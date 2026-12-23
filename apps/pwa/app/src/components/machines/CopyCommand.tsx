import { Button } from "@app/ui";
import type { PairCode } from "../../hooks/machines/usePairCode.ts";

export function CopyCommand({ pair }: { pair: PairCode }) {
  return (
    <Button main wide disabled={!pair.command} onClick={pair.copy} testId="copy-command">
      {pair.copied ? "Copied" : "Copy Command"}
    </Button>
  );
}
