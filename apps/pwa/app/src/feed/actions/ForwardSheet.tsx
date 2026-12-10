import { Icon, Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { actions, useActions } from "./actions.ts";

/** Forward to (design system 48): New thread, the project's open threads, then the done ones behind "N more". */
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
  const row = (t: (typeof ts)[number]) => (
    <MCell key={t.id} label={t.title} onClick={() => void actions.send(c, m, t.id)} testId="forward-thread" />
  );
  return (
    <Sheet title="Forward to" onClose={() => actions.forward(null)} detent="partial">
      <Grp>
        <MCell
          label="New thread"
          right={<Icon name="plus" size="s" className="l2" />}
          onClick={() => void actions.send(c, m, "")}
          testId="forward-new"
        />
      </Grp>
      {open.length > 0 && <Grp>{open.map(row)}</Grp>}
      {done.length > 0 && (
        <Grp>
          {(more ? done : done.slice(0, 1)).map(row)}
          {!more && done.length > 1 && (
            <MCell
              label={<span className="l2">{done.length - 1} more ›</span>}
              onClick={() => setMore(true)}
            />
          )}
        </Grp>
      )}
    </Sheet>
  );
}
