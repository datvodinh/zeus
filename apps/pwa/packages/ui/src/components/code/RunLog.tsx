import { Button } from "../basics/Button.tsx";

export function RunLog({
  title,
  status,
  lines,
  onRunAgain,
}: {
  title: string;
  status: string;
  lines: string[];
  onRunAgain?: () => void;
}) {
  return (
    <div className="col" style={{ gap: 12 }} data-testid="run-log">
      <div className="row">
        <div className="col">
          <b className="t-t3">{title}</b>
          <small className="t-fn l2">{status}</small>
        </div>
        <span className="sp" />
        {onRunAgain && <Button label="Run Again" variant="primary" size="large" onClick={onRunAgain} />}
      </div>
      <pre
        className="code mono"
        style={{ margin: 0, padding: 14, whiteSpace: "pre-wrap", color: "var(--l2)" }}
      >
        {lines.join("\n")}
      </pre>
    </div>
  );
}
