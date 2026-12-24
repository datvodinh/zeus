import { Segmented } from "@app/ui";
import type { PairCode } from "../../hooks/machines/usePairCode.ts";
import { count } from "../../lib/format.ts";
import { Command } from "../form/Command.tsx";

const systems = ["Mac", "Linux", "Windows"] as const;

export function PairCommand({ pair }: { pair: PairCode }) {
  const left = pair.minutesLeft;
  const once = left > 0 ? `It works once, for ${count(left, "minute")}.` : "It works once.";
  return (
    <div className="joins" data-testid="pair-command">
      <Segmented
        options={systems}
        value={systems[pair.os] ?? "Mac"}
        place="wide"
        label="System"
        onChange={(v) => pair.setOs(systems.indexOf(v))}
      />
      {pair.expired && (
        <p className="lead t-sub" data-testid="pair-expired">
          The command you copied before has expired. Use this one.
        </p>
      )}
      <p className="lead t-sub t2" data-testid="pair-time">
        Paste this in its terminal. {once}
      </p>
      <Command text={pair.command || "Getting a code"} testId="command" className="tall" />
    </div>
  );
}
