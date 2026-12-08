import { repoLine } from "../../lib/repos.ts";

/** A project's chat before its first message: its name, its repositories and the coordinator's computer, and three
 * first messages to send with a click. */
export function NewChat({
  name,
  repos,
  host,
  away,
  onSend,
}: {
  name: string;
  repos: string[];
  host: string;
  away: boolean;
  onSend: (text: string) => void;
}) {
  const starts =
    repos.length > 0
      ? ["Look around the code", "Run the tests", "What changed this week?"]
      : ["What can you do?", "Help me plan something", "Look something up"];
  return (
    <div className="col" style={{ height: "100%", paddingBottom: 120 }} data-testid="new-chat">
      <div className="col" style={{ flex: 1, alignItems: "center", justifyContent: "center", gap: 6 }}>
        <b style={{ fontSize: 20 }}>{name}</b>
        <span className="l2" data-testid="new-chat-line">
          {[repoLine(repos), host].filter(Boolean).join(" · ")}
        </span>
      </div>
      {!away && (
        <div
          className="row"
          style={{ gap: 8, justifyContent: "center", flexWrap: "wrap" }}
          data-testid="first-messages"
        >
          {starts.map((s) => (
            <button
              key={s}
              type="button"
              className="mbtn lg"
              onClick={() => onSend(s)}
              data-testid="first-message"
            >
              {s}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
