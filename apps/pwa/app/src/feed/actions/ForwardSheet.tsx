import type { ThreadVm } from "@app/client";
import { Row, Rows, Sheet } from "@app/ui";
import { useState } from "react";
import { useClient, useView } from "../../hooks/useClient.ts";
import { actions, useActions } from "./actions.ts";

export function ForwardHost() {
  const m = useActions().forwarding;
  return m ? <ForwardSheet project={m.project} /> : null;
}

function ForwardSheet({ project }: { project: string }) {
  const c = useClient();
  const m = useActions().forwarding;
  const ts = useView([`chat:${project}`], (c) => c.core.threads(project)).toSorted(
    (a, b) => b.updatedMs - a.updatedMs,
  );
  const [more, setMore] = useState(false);
  if (!m) return null;
  const open = ts.filter((t) => t.state !== "done");
  const done = ts.filter((t) => t.state === "done");
  const row = (t: ThreadVm) => (
    <Row key={t.id} label={t.title} onClick={() => void actions.send(c, m, t.id)} testId="forward-thread" />
  );
  return (
    <Sheet title="Forward To" onClose={() => actions.forward(null)}>
      <Rows>
        <Row label="New Thread" onClick={() => void actions.send(c, m, "")} testId="forward-new" />
      </Rows>
      {open.length > 0 && <Rows>{open.map(row)}</Rows>}
      {done.length > 0 && (
        <Rows head="Done">
          {(more ? done : done.slice(0, 3)).map(row)}
          {!more && done.length > 3 && (
            <Row label={<span className="t2">{done.length - 3} more</span>} onClick={() => setMore(true)} />
          )}
        </Rows>
      )}
    </Sheet>
  );
}
