import { SentFiles } from "../files/SentFiles.tsx";
import type { Pending, Uploads } from "./uploads.ts";
import { uploads } from "./uploads.ts";

/** Messages waiting for their uploads (ChatScreen.swift, PendingBubble): the files and the words at half strength,
 * "Sending" under them. */
export function PendingSends({
  project,
  pending,
  u = uploads,
}: {
  project: string;
  pending: Pending[];
  u?: Uploads;
}) {
  return pending.map((p) => (
    <div key={p.id} className="col pendmsg" data-testid="pending-message">
      <SentFiles
        project={project}
        dim
        files={u.of(p.files).map((it) => ({ path: it.path || it.name, size: it.size, mime: it.mime }))}
      />
      {p.text && <div className="me pendtext">{p.text}</div>}
      <span className="t-fn l3">Sending</span>
    </div>
  ));
}
