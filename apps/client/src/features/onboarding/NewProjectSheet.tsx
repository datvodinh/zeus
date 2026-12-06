import { Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import {
  type Choice,
  type Reachable,
  RepositoryGroup,
  slugOf,
} from "../../components/repository/RepositoryGroup.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { repoTitle } from "../../lib/repos.ts";
import { CoordinatorRow, hostsOf } from "./CoordinatorRow.tsx";

/** New Project: name, the coordinator's computer, its one GitHub repository, machines and environment. */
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
  const reach = useLoad((c) => c.call("repositoryList", {}, "repositories"), []);
  const [name, setName] = useState("");
  // The name a chosen repository filled in.
  const [filled, setFilled] = useState("");
  const [choice, setChoice] = useState<Choice>({ repo: "", make: false });
  const [owner, setOwner] = useState("");
  const [machine, setMachine] = useState("all");
  const [env, setEnv] = useState("dev");
  const [chosen, setChosen] = useState("");
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const list = repos.data?.items ?? [];
  const reachable = reach.data as Reachable | undefined;
  const machines = fleet.machines.filter((m) => m.status === "approved" && m.role !== "coordinator");
  const { hosts, first } = hostsOf(fleet.machines);
  // Yours once you choose, else a computer that has the repository checked out, else the first that can host.
  const has = list.find((r) => r.repo === choice.repo)?.machines ?? [];
  const near = hosts.find((m) => m.online && has.includes(m.id))?.id;
  const host = hosts.some((m) => m.id === chosen) ? chosen : (near ?? first);
  const org = owner || reachable?.owners[0] || "";
  const repository = choice.make ? (org && slugOf(name) ? `${org}/${slugOf(name)}` : "") : choice.repo;
  const choose = (c: Choice) => {
    const off = !c.make && c.repo === choice.repo && !choice.make;
    const next = off ? { repo: "", make: false } : c;
    setChoice(next);
    if (name === filled) {
      const title = next.repo ? repoTitle(next.repo) : "";
      setFilled(title);
      setName(title);
    }
  };
  const places = (repo: string) => {
    const ids = list.find((r) => r.repo === repo)?.machines ?? [];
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
      <RepositoryGroup
        reach={reachable}
        loaded={reach.data !== undefined}
        choice={choice}
        onChoose={choose}
        owner={org}
        onOwner={setOwner}
        newName={slugOf(name)}
        places={places}
      />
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
        {failed}
      </p>
      <SheetFoot
        onBack={onClose}
        primary={busy ? "Creating" : "Create"}
        disabled={!name.trim() || !host || !repository}
        busy={busy}
        onPrimary={async () => {
          setBusy(true);
          setFailed("");
          try {
            const r = await c.call(
              "projectCreate",
              {
                name: name.trim(),
                instructions: "",
                repository,
                makeRepository: choice.make,
                machines: machine === "all" ? [] : [machine],
                env,
                coordinatorMachine: host,
              },
              "project",
            );
            onCreated(r.project?.id ?? "");
          } catch (e) {
            setFailed(createFailed(e, repository));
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

/** Why Create failed, in words: the broker's error codes for a repository, else the generic line. */
function createFailed(e: unknown, repository: string): string {
  const msg = String((e as { message?: string }).message ?? e);
  if (msg.includes("repository_taken")) return `${repository} belongs to another project`;
  if (msg.includes("repository_exists")) return `${repository} exists already: choose it from the list`;
  if (msg.includes("repository_unreachable")) return `The GitHub App can’t push to ${repository}`;
  if (msg.includes("no_github_app")) return "This broker has no GitHub App";
  return "Couldn’t create the project";
}
