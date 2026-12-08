import { Segmented } from "@app/ui";
import type { PairCode } from "../../hooks/usePairCode.ts";

/** The one command (with its code) that pairs a computer, for Mac, Linux or Windows. */
export function PairCommand({ pair }: { pair: PairCode }) {
  const { command, code } = pair;
  const word = code.split("#")[0] ?? "";
  const i = code ? command.indexOf(code) : -1;
  return (
    <div className="col formseg" style={{ gap: 12 }} data-testid="pair-command">
      <Segmented
        options={["Mac", "Linux", "Windows"]}
        selected={pair.os}
        onSelect={pair.setOs}
        label="Operating system"
      />
      <div className="cmdbox" data-testid="command">
        <span>
          {i >= 0 ? (
            <>
              {command.slice(0, i)}
              <b>{word}</b>
              {command.slice(i + word.length)}
            </>
          ) : (
            command
          )}
        </span>
      </div>
    </div>
  );
}
