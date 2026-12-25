import { WaitLine } from "../chrome/WaitLine.tsx";

export function PairStatus({ error, text = "Waiting for your machine" }: { error?: string; text?: string }) {
  if (error)
    return (
      <p className="waiting red t-sub" role="status" data-testid="pair-error">
        {error}
      </p>
    );
  return <WaitLine testId="pair-waiting">{text}</WaitLine>;
}
