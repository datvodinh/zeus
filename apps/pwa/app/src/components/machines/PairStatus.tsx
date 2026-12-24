import { Face } from "../glass/index.ts";

export function PairStatus({ error, text = "Waiting for your machine" }: { error?: string; text?: string }) {
  if (error)
    return (
      <p className="waiting red t-sub" role="status" data-testid="pair-error">
        {error}
      </p>
    );
  return (
    <p className="waiting t2 t-sub" role="status" data-testid="pair-waiting">
      <Face mood="search" size={28} />
      {text}
    </p>
  );
}
