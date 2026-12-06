import type { MachineVm, ThreadVm } from "@app/client";
import { MachineCard, Pill } from "@app/ui";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useWide } from "../../hooks/useWide.ts";
import { envWord } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { AddMachineSheet } from "./AddMachineSheet.tsx";
import { FaceOf } from "./FaceOf.tsx";
import { MachineDetail } from "./MachineDetail.tsx";
import { NodeDetail } from "./NodeDetail.tsx";
import { activityOf, useWorkByMachine } from "./useWorkByMachine.ts";

// Workers (machines on the wire): card grid, detail (live screen, access, leases), and the Add a Machine sheet.
/** OS tabs, the one command with its code, Copy, and a waiting spinner. */
export function MachinesScreen({ id, adding }: { id?: string; adding?: boolean }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const work = useWorkByMachine();
  const [q, setQ] = useState("");
  const [add, setAddState] = useState(!!adding);
  // The sidebar's plus opens the sheet by address (/workers/new); closing it returns to the list.
  const setAdd = (on: boolean) => {
    setAddState(on);
    if (!on && adding) navigate("/workers", true);
  };
  const wide = useWide();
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
            label: "Add Worker",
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
          large={!wide}
          title="Workers"
          left={!wide && <Back to="/settings" label="Settings" />}
          right={
            wide ? (
              toolbar
            ) : (
              <Gb icon="plus" label="Add Worker" onClick={() => setAdd(true)} testId="add-machine" />
            )
          }
        />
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
            ? `Node · ${envWord[sel.env] ?? sel.env}`
            : sel.role === "coordinator"
              ? `Coordinator · ${stateWord(sel)}`
              : `${envWord[sel.env] ?? sel.env} · ${activityOf(sel) === "work" ? "working" : activityOf(sel) === "idle" ? "idle" : "asleep"}`
        }
        left={!wide && <Back to="/workers" />}
        right={wide ? toolbar : undefined}
      />
      <div className="mcols">
        <div className="mlist hide-mob" style={{ width: 260 }}>
          {list.map((m) => (
            <button
              key={m.id}
              type="button"
              className={`mrow ${m.id === sel.id ? "on" : ""}`}
              style={{ alignItems: "center", width: "100%", textAlign: "left" }}
              onClick={() => navigate(`/workers/${m.id}`)}
            >
              <span className="col" style={{ minWidth: 0 }}>
                <b>{m.name}</b>
                <small>
                  {m.role === "coordinator" ? stateWord(m) : `${envWord[m.env] ?? m.env} · ${stateWord(m)}`}
                </small>
              </span>
            </button>
          ))}
        </div>
        <div className="mdet">
          {sel.role === "capability" && sel.status !== "pending" ? (
            <NodeDetail m={sel} />
          ) : (
            <MachineDetail m={sel} working={work.get(sel.id) ?? []} />
          )}
        </div>
      </div>
      {add && <AddMachineSheet onClose={() => setAdd(false)} />}
    </>
  );
}

function stateWord(m: MachineVm): string {
  if (m.status === "pending") return "Waiting for approval";
  const a = activityOf(m);
  if (m.role === "capability") return a === "off" ? "Asleep" : "Idle";
  if (m.role === "coordinator") return a === "off" ? "Asleep" : hostedWord(m);
  return a === "work" ? "Working" : a === "idle" ? "Ready" : "Asleep";
}

function hostedWord(m: MachineVm): string {
  const n = m.hostedProjects.length;
  return n === 1 ? "1 project" : `${n} projects`;
}

function MachineCardLive({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  if (m.role === "capability")
    return (
      <MachineCard
        name={m.name}
        state={activityOf(m) === "off" ? "off" : "idle"}
        subtitle={`${envWord[m.env] ?? m.env} · ${stateWord(m)}`}
        screen={
          <>
            <span className="t-t2" data-testid="node-face">
              {m.commands.length} {m.commands.length === 1 ? "command" : "commands"}
            </span>
            <Pill label="Node" />
          </>
        }
        onClick={() => navigate(`/workers/${m.id}`)}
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
        onClick={() => navigate(`/workers/${m.id}`)}
      />
    );
  return (
    <MachineCard
      name={m.name}
      state={activityOf(m)}
      subtitle={`${envWord[m.env] ?? m.env} · ${stateWord(m)}`}
      screen={
        working.length > 0 ? (
          <FaceOf threads={working} none={<span className="t-fn l3">No screen</span>} />
        ) : undefined
      }
      onClick={() => navigate(`/workers/${m.id}`)}
    />
  );
}
