import type { SetupItem } from "@app/protocol";
import { useEffect } from "react";
import { CommandBox } from "../../components/form/CommandBox.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";

function Item({ it }: { it: SetupItem }) {
  return (
    <div className="mcell setupcell" data-testid={`setup-${it.key}`}>
      <span>{it.title}</span>
      {it.text && <span className="sub">{it.text}</span>}
      {it.command && <CommandBox command={it.command} testId={`setup-${it.key}-command`} />}
    </div>
  );
}

/** What is left to finish on a computer, gone once the list is empty. Copy only puts a command on the clipboard. */
export function MachineSetup({ id }: { id: string }) {
  const c = useClient();
  const list = useLoad((c) => c.call("machineList", {}, "machines"), [id]);
  const { reload } = list;
  useEffect(() => {
    const stop = c.watch(["fleet"]);
    const off = c.onChange((stream) => {
      if (stream === "fleet") reload();
    });
    return () => {
      off();
      stop();
    };
  }, [c, reload]);
  const items = list.data?.machines.find((m) => m.id === id)?.setup ?? [];
  if (items.length === 0) return null;
  return (
    <div>
      <Grp head="Finish Setup" testId="machine-setup">
        {items.map((it) => (
          <Item key={it.key} it={it} />
        ))}
      </Grp>
      <div className="setupnote">Checked when the computer starts and every hour after.</div>
    </div>
  );
}
