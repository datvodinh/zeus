import { Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { repoName, repoTitle } from "../../lib/repos.ts";
import { CoordinatorRow, hostsOf } from "./CoordinatorRow.tsx";
import { RepoCell } from "./RepoCell.tsx";

/** New Project: name, the coordinator's computer, repositories with their computers, machines and environment. */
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
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const joined = fleet.machines.filter((m) => m.status === "approved").length;
  const repos = useLoad((c) => c.call("repoList", {}, "repos"), [joined]);
  const [name, setName] = useState("");
  // The name a picked repository filled in.
  const [filled, setFilled] = useState("");
  const [picked, setPicked] = useState<string[]>([]);
  const [machine, setMachine] = useState("all");
  const [env, setEnv] = useState("dev");
  const [chosen, setChosen] = useState("");
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const list = repos.data?.items ?? [];
  const machines = fleet.machines.filter((m) => m.status === "approved" && m.role !== "coordinator");
  const { hosts, first } = hostsOf(fleet.machines);
  // Yours once you choose, else a computer that has the first repository you picked, else the first that can host.
  const has = list.find((r) => r.repo === picked[0])?.machines ?? [];
  const near = hosts.find((m) => m.online && has.includes(m.id))?.id;
  const host = hosts.some((m) => m.id === chosen) ? chosen : (near ?? first);
  const toggle = (repo: string) => {
    const now = picked.includes(repo) ? picked.filter((x) => x !== repo) : [...picked, repo];
    setPicked(now);
    if (now.length === 0 && name === filled) setName("");
    if (now.length > picked.length && !name.trim()) {
      setFilled(repoTitle(repo));
      setName(repoTitle(repo));
    }
  };
  const places = (ids: string[]) => {
    const on = fleet.machines.filter((m) => ids.includes(m.id));
    const off = on.length > 0 && !on.some((m) => m.online);
    return [...on.map((m) => m.name), ...(off ? ["offline"] : [])].join(" · ");
  };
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
            <RepoCell
              key={r.repo}
              name={repoName(
                r.repo,
                list.map((x) => x.repo),
              )}
              places={places(r.machines)}
              on={picked.includes(r.repo)}
              onClick={() => toggle(r.repo)}
            />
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
      <p className="err" style={{ minHeight: 20, textAlign: "center" }} data-testid="create-failed">
        {failed && "Couldn’t create the project"}
      </p>
      <SheetFoot
        onBack={onClose}
        primary={busy ? "Creating" : "Create"}
        disabled={!name.trim() || !host}
        busy={busy}
        onPrimary={async () => {
          setBusy(true);
          setFailed(false);
          try {
            const r = await c.call(
              "projectCreate",
              {
                name: name.trim(),
                instructions: "",
                repos: picked,
                machines: machine === "all" ? [] : [machine],
                env,
                coordinatorMachine: host,
              },
              "project",
            );
            onCreated(r.project?.id ?? "");
          } catch {
            setFailed(true);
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
