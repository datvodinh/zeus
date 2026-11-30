import type { CheckRun } from "@app/protocol";
import { Icon } from "@app/ui";
import { useState } from "react";

const words: Record<string, string> = {
  passed: "Passed",
  failed: "Failed",
  running: "Running",
  skipped: "Skipped",
};

/** What a pull request's checks add up to: "6 passed", "1 failed", "2 running". */
export function checksWord(state: string, checks: CheckRun[]): string {
  const n = (s: string) => checks.filter((c) => c.state === s).length;
  if (state === "failed") return checks.length ? `${n("failed")} failed` : "Failed";
  if (state === "running") return checks.length ? `${n("running")} running` : "Running";
  if (state === "passed") return checks.length ? `${n("passed")} passed` : "Passed";
  return "";
}

export function CheckMark({ state }: { state: string }) {
  if (state === "failed")
    return (
      <span className="gfail">
        <Icon name="x" size="xs" />
      </span>
    );
  if (state === "passed") return <Icon name="check" size="xs" className="gpass" />;
  return <span className="gring" />;
}

/** The checks on a pull request's head: one row, open by itself when one failed. */
export function Checks({ state, checks, denied }: { state: string; checks: CheckRun[]; denied: boolean }) {
  const [open, setOpen] = useState<boolean | null>(null);
  if (denied || state === "unknown" || state === "none" || !state) return null;
  const shown = open ?? state === "failed";
  return (
    <div className="gwellr" data-testid="checks">
      <button
        type="button"
        className="gcheck head"
        aria-expanded={shown}
        onClick={() => setOpen(!shown)}
        data-testid="checks-row"
      >
        Checks
        <span className="sp" />
        <span className="gsum">
          <CheckMark state={state} /> {checksWord(state, checks)}
        </span>
        {!shown && <Icon name="chevR" size="xs" className="l3" />}
      </button>
      {shown &&
        checks.map((c) => {
          const body = (
            <>
              <CheckMark state={c.state} />
              <span className="gcn">{c.name}</span>
              <span className="l2 gcd">{c.detail || words[c.state] || c.state}</span>
            </>
          );
          return c.url ? (
            <a
              key={c.name}
              className="gcheck"
              href={c.url}
              target="_blank"
              rel="noreferrer"
              data-testid="check"
            >
              {body}
            </a>
          ) : (
            <div key={c.name} className="gcheck" data-testid="check">
              {body}
            </div>
          );
        })}
    </div>
  );
}
