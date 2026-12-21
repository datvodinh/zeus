import type { MachineVm, ThreadVm } from "@app/client";
import { CoverArt, MachineCard, Pill } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useHold } from "../../components/menu/useHold.ts";
import { useView } from "../../hooks/useClient.ts";
import { usePress } from "../../hooks/usePress.ts";
import { useWide, useWideWindow } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { AddMachineSheet } from "./AddMachineSheet.tsx";
import { FaceOf } from "./FaceOf.tsx";
import { MachineDetail } from "./MachineDetail.tsx";
import { NodeDetail } from "./NodeDetail.tsx";
import { PhoneRows } from "./PhoneRows.tsx";
import { activityOf, useWorkByMachine } from "./useWorkByMachine.ts";

// Machines: card grid, detail (live screen, access, leases), and the Add a Machine sheet.
/** OS tabs, the one command with its code, Copy, and a waiting spinner. */
export function MachinesScreen({
  id,
  adding,
  addPress = 0,
  screens,
}: {
  id?: string;
  adding?: boolean;
  addPress?: number;
  /** The machine's Screen group, from the desktops feature through the shell. */
  screens?: (m: MachineVm) => ReactNode;
}) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const work = useWorkByMachine();
  const [q, setQ] = useState("");
  const [add, setAddState] = useState(!!adding);
  // The address /machines/new opens the sheet; closing it returns to the list.
  const setAdd = (on: boolean) => {
    setAddState(on);
    if (!on && adding) navigate("/machines", true);
  };
  // The Machines page's plus, outside this page.
  usePress(addPress, () => setAddState(true));
  const wide = useWide();
  const phone = !useWideWindow();
  const list = fleet.machines.filter(
    (m) => m.status !== "revoked" && m.name.toLowerCase().includes(q.toLowerCase()),
  );
  const sel = id ? fleet.machines.find((m) => m.id === id) : undefined;
  const toolbar = (
    <>
      <Mg
        items={[
          {
            icon: "plus",
            label: "Add a Machine",
            show: wide,
            onClick: () => setAdd(true),
            testId: "add-machine",
          },
        ]}
      />
      <SearchField value={q} onChange={setQ} />
    </>
  );
  if (!sel)
    return (
      <>
        <Tbar
          title="Machines"
          right={
            wide ? (
              toolbar
            ) : (
              <Gb icon="plus" label="Add a Machine" onClick={() => setAdd(true)} testId="add-machine" />
            )
          }
        />
        {phone && (
          <div className="col vs" style={{ padding: "4px 16px 0" }}>
            <PhoneRows />
            <div className="mh" data-testid="machines-label">
              Machines
            </div>
          </div>
        )}
        <div className="mgridc" data-testid="machines-grid">
          {list.map((m) => (
            <MachineCardLive key={m.id} m={m} working={work.get(m.id) ?? []} />
          ))}
        </div>
        {add && <AddMachineSheet onClose={() => setAdd(false)} />}
      </>
    );
  return (
    <>
      <Tbar
        title={sel.name}
        sub={
          sel.role === "capability"
            ? `Node · ${stateWord(sel)}`
            : sel.role === "coordinator"
              ? `Coordinator · ${stateWord(sel)}`
              : stateWord(sel, work.get(sel.id)?.length)
        }
        left={<Back to="/machines" label="Machines" />}
      />
      <div className="mcols">
        <div className="mdet page-col">
          {sel.role === "capability" && sel.status !== "pending" ? (
            <NodeDetail m={sel} />
          ) : (
            <MachineDetail m={sel} working={work.get(sel.id) ?? []} screens={screens?.(sel)} />
          )}
        </div>
      </div>
      {add && <AddMachineSheet onClose={() => setAdd(false)} />}
    </>
  );
}

function stateWord(m: MachineVm, working = 0): string {
  if (m.status === "pending") return "Waiting for approval";
  const a = activityOf(m, working);
  if (m.role === "capability") return a === "off" ? "Asleep" : "Idle";
  if (m.role === "coordinator") return a === "off" ? "Asleep" : hostedWord(m);
  return a === "work" ? "Working" : a === "idle" ? "Idle" : "Asleep";
}

function hostedWord(m: MachineVm): string {
  const n = m.hostedProjects.length;
  return n === 1 ? "1 project" : `${n} projects`;
}

/** A machine's tile with its menu by right-click or hold: Open, and its editor for a computer that runs threads. */
function MachineCardLive({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  const hold = useHold(() => ({
    testId: "machine-menu",
    items: [
      {
        label: "Open",
        icon: "chevR",
        onSelect: () => navigate(`/machines/${m.id}`),
        testId: "hold-open-machine",
      },
      ...(m.role === "capability" || m.role === "coordinator"
        ? []
        : [
            {
              label: "Open in Editor",
              icon: "code" as const,
              onSelect: () => navigate(`/machines/${m.id}/editor`),
              testId: "hold-edit-machine",
            },
          ]),
    ],
  }));
  return (
    <div {...hold} style={{ display: "contents" }}>
      <MachineTile m={m} working={working} />
    </div>
  );
}

function MachineTile({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  if (m.role === "capability")
    return (
      <MachineCard
        name={m.name}
        state={activityOf(m) === "off" ? "off" : "idle"}
        subtitle={stateWord(m)}
        screen={
          <>
            <span className="t-t2" data-testid="node-face">
              {m.commands.length} {m.commands.length === 1 ? "command" : "commands"}
            </span>
            <Pill label="Node" />
          </>
        }
        onClick={() => navigate(`/machines/${m.id}`)}
      />
    );
  if (m.role === "coordinator")
    return (
      <MachineCard
        name={m.name}
        state={activityOf(m) === "off" ? "off" : "idle"}
        subtitle={stateWord(m)}
        screen={
          <>
            <span className="t-t2" data-testid="coordinator-face">
              {hostedWord(m)}
            </span>
            <Pill label="Coordinator" />
          </>
        }
        onClick={() => navigate(`/machines/${m.id}`)}
      />
    );
  return (
    <MachineCard
      name={m.name}
      state={activityOf(m, working.length)}
      subtitle={stateWord(m, working.length)}
      art={m.id}
      screen={working.length > 0 ? <FaceOf threads={working} none={<CoverArt seed={m.id} />} /> : undefined}
      onClick={() => navigate(`/machines/${m.id}`)}
    />
  );
}
