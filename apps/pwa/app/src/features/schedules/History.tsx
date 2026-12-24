import type { ScheduleRun } from "@app/protocol";
import { cx } from "@app/ui";
import { dayTime } from "../../lib/format.ts";
import { isBad, isLive, ranAt, result, tookMs } from "./words.ts";

const SHOWN = 14;
const LEAST = 12;

export function History({ runs }: { runs: ScheduleRun[] }) {
  const ended = runs.filter((r) => !isLive(r));
  const bars = ended.slice(0, SHOWN).toReversed();
  const [last] = ended;
  if (!last) return null;
  const longest = Math.max(1, ...bars.map(tookMs));
  return (
    <div className="card k-hist">
      <div className="hist" aria-hidden="true">
        {bars.map((r, i) => (
          <i
            key={r.id}
            className={cx(isBad(r) ? "bad" : r === last && "last")}
            style={{
              height: `${Math.max(LEAST, (tookMs(r) / longest) * 100)}%`,
              gridColumnStart: i === 0 ? SHOWN - bars.length + 1 : undefined,
            }}
          />
        ))}
      </div>
      <div className="row t-small t3 num ends-apart">
        <span>{bars.length === 1 ? "1 run" : `${bars.length} runs`}</span>
        <span>{`${dayTime(ranAt(last))}, ${result(last).toLowerCase()}`}</span>
      </div>
    </div>
  );
}
