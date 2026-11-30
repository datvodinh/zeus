import { Icon, Sheet } from "@app/ui";
import { useState } from "react";
import { Check } from "../../components/form/Check.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { CoordinatorRow, hostsOf } from "./CoordinatorRow.tsx";

/** New Project: name, the coordinator's computer, repositories, machines and environment. */
export function NewProjectSheet({
  onCreated,
  onClose,
  onAddMachine,
  standalone,
}: {
  onCreated: (id: string) => void;
  onClose: () => void;
  /** With no computer that can run a coordinator, the Coordinator row asks for one. */
  onAddMachine?: () => void;
  standalone?: boolean;
}) {
  const c = useClient();
  const repos = useLoad((c) => c.call("repoList", {}, "repos"), []);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [name, setName] = useState("");
  const [picked, setPicked] = useState<string[] | null>(null);
  const [machine, setMachine] = useState("all");
  const [env, setEnv] = useState("dev");
  const [chosen, setChosen] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const list = repos.data?.repos ?? [];
  const sel = picked ?? [];
  const machines = fleet.machines.filter((m) => m.status === "approved" && m.role !== "coordinator");
  const { hosts, first } = hostsOf(fleet.machines);
  const host = hosts.some((m) => m.id === chosen) ? chosen : first;
  const body = (
    <>
      <Grp>
        <MCell
          label="Name"
          right={
            <input
              className="field-in"
              aria-label="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              data-testid="project-name"
              autoFocus
            />
          }
        />
      </Grp>
      <Grp>
        <CoordinatorRow hosts={hosts} value={host} onChange={setChosen} onAdd={onAddMachine ?? onClose} />
      </Grp>
      {list.length > 0 && (
        <Grp head="Repositories">
          {list.map((r) => (
            <button
              type="button"
              key={r}
              className="mcell"
              style={{ width: "100%", textAlign: "left" }}
              role="checkbox"
              aria-checked={sel.includes(r)}
              onClick={() => setPicked(sel.includes(r) ? sel.filter((x) => x !== r) : [...sel, r])}
            >
              <Icon name="pr" size="s" />
              <span>{r}</span>
              <Check on={sel.includes(r)} />
            </button>
          ))}
        </Grp>
      )}
      <Grp>
        <MCell
          label="Machines"
          right={
            <Popup
              label="Machines"
              value={machine}
              onChange={setMachine}
              options={[
                { value: "all", label: "All" },
                ...machines.map((m) => ({ value: m.id, label: m.name })),
              ]}
            />
          }
        />
        <MCell
          label="Environment"
          right={
            <Popup
              label="Environment"
              value={env}
              onChange={setEnv}
              options={[
                { value: "dev", label: "Dev" },
                { value: "staging", label: "Staging" },
                { value: "prod", label: "Prod" },
              ]}
              testId="project-env"
            />
          }
        />
      </Grp>
      {err && <p className="err">{err}</p>}
      <SheetFoot
        onBack={onClose}
        primary="Create Project"
        disabled={!name.trim() || !host}
        busy={busy}
        onPrimary={async () => {
          setBusy(true);
          try {
            const r = await c.call(
              "projectCreate",
              {
                name: name.trim(),
                instructions: "",
                repos: sel,
                machines: machine === "all" ? [] : [machine],
                env,
                coordinatorMachine: host,
              },
              "project",
            );
            onCreated(r.project?.id ?? "");
          } catch (e) {
            setErr((e as Error).message);
          } finally {
            setBusy(false);
          }
        }}
      />
    </>
  );
  if (standalone)
    return (
      <div className="onb" data-testid="new-project-sheet">
        <h1>New Project</h1>
        <div className="col" style={{ gap: 14 }}>
          {body}
        </div>
      </div>
    );
  return (
    <Sheet title="New Project" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="new-project-sheet">
        {body}
      </div>
    </Sheet>
  );
}
