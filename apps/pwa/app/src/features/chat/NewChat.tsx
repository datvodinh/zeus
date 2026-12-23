import type { Look } from "@app/ui";
import { Face } from "../../components/glass/index.ts";

export function NewChat({ name, look }: { name: string; look: Look }) {
  return (
    <div className="center first" data-testid="new-chat">
      <Face look={look} mood="hello" whole />
      <b className="t-title" data-testid="new-chat-line">
        {name}
      </b>
    </div>
  );
}

const starts = ["Look around the code", "Run the tests", "What changed this week?"];

export function Starts({ onSend }: { onSend: (text: string) => void }) {
  return starts.map((s) => (
    <button
      key={s}
      type="button"
      className="press ghost"
      onClick={() => onSend(s)}
      data-testid="first-message"
    >
      {s}
    </button>
  ));
}
