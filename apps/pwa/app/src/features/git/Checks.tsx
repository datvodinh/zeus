import type { CheckRun } from "@app/protocol";
import { Icon, Rows } from "@app/ui";

const words: Record<string, string> = {
  passed: "Passed",
  failed: "Failed",
  running: "Running",
  skipped: "Skipped",
};

const order = ["failed", "running", "passed", "skipped"];

export function Checks({ checks }: { checks: CheckRun[] }) {
  const sorted = checks.toSorted((a, b) => order.indexOf(a.state) - order.indexOf(b.state));
  return (
    <Rows testId="checks">
      {sorted.map((c) => {
        const body = (
          <>
            <span className="one">{c.name}</span>
            <span className="val one">{c.detail || words[c.state] || c.state}</span>
            {c.url && <Icon name="chevR" size={15} className="chev" />}
          </>
        );
        return c.url ? (
          <a key={c.name} href={c.url} target="_blank" rel="noreferrer" data-testid="check">
            {body}
          </a>
        ) : (
          <div key={c.name} data-testid="check">
            {body}
          </div>
        );
      })}
    </Rows>
  );
}
