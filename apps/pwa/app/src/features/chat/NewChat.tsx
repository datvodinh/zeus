import type { Look } from "@app/ui";
import { Face } from "../../components/glass/index.ts";

export function NewChat({ name, look, away }: { name: string; look: Look; away: string }) {
  return (
    <div className="center first" data-testid="new-chat">
      <Face look={look} mood={away ? "sleep" : "hello"} whole />
      <b className="t-title" data-testid="new-chat-line">
        {name}
      </b>
      {away && <p className="t-body t2">Its messages are on {away}, which is offline.</p>}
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
