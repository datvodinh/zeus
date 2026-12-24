import { Button } from "@app/ui";
import { useState } from "react";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { useMachines } from "../../hooks/machines/useMachines.ts";
import { usePress } from "../../hooks/page/usePress.ts";
import { useView } from "../../hooks/useClient.ts";
import { useThreadsOn } from "../../hooks/useThreadsOn.ts";
import { useLater } from "../../lib/later.ts";
import { navigate } from "../../lib/router.ts";
import { machinePath } from "../../lib/window/desktop.ts";
import { useOfferFirst } from "../../lib/window/inspector.ts";
import { AddMachineSheet } from "./AddMachineSheet.tsx";
import { MachineTile } from "./MachineTile.tsx";

const MANY = 12;

export function MachinesScreen({
  adding,
  addPress = 0,
  on,
}: {
  adding?: boolean;
  addPress?: number;
  on?: string;
}) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const { machines } = useMachines();
  const threads = useThreadsOn();
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(!!adding);
  usePress(addPress, () => setAdd(true));
  const out = useLater();
  const all = fleet.machines.filter((m) => m.status !== "revoked" && !out.has(m.id));
  const shown = all.filter((m) => m.name.toLowerCase().includes(q.trim().toLowerCase()));
  useOfferFirst("/machines", all[0] && machinePath(all[0].id));
  const close = () => {
    setAdd(false);
    if (adding) navigate("/machines", true);
  };
  return (
    <>
      {all.length > MANY && (
        <div className="over-list">
          <SearchField value={q} onChange={setQ} />
        </div>
      )}
      {all.length === 0 && fleet.loaded ? (
        <Nothing words="No machines yet" item="laptop" testId="machines-empty">
          <Button main onClick={() => setAdd(true)} testId="add-machine-zero">
            Add a Machine
          </Button>
        </Nothing>
      ) : (
        <div className="tiles" data-testid="machines-grid">
          {shown.map((m) => (
            <MachineTile
              key={m.id}
              m={m}
              info={machines.find((x) => x.id === m.id)}
              threads={threads.get(m.id) ?? []}
              on={m.id === on}
            />
          ))}
        </div>
      )}
      {add && <AddMachineSheet onClose={close} />}
    </>
  );
}
