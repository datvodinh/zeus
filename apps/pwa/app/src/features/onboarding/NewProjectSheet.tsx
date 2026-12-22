import { RequestError } from "@app/client";
import { Icon } from "@app/ui";
import { useEffect, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { RepositoryPicker } from "../../components/repository/RepositoryPicker.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { CoordinatorRow, hostsOf } from "./CoordinatorRow.tsx";
import { freshFace, ProjectFace } from "./ProjectFace.tsx";
import { useRepositoryChoice } from "./useRepositoryChoice.ts";

/** New Project (component 54). A sheet with the round close on a phone; on the desk a dialog with Cancel beside
 * Create at the trailing edge (design system 03, Dialogs). */
export function NewProjectSheet({
  onCreated,
  onClose,
  onAddMachine,
  standalone,
  onLater,
}: {
  onCreated: (id: string) => void;
  onClose: () => void;
  /** With no computer that can run a coordinator, the Coordinator row asks for one. */
  onAddMachine?: () => void;
  standalone?: boolean;
  /** Standalone, Skip: leave without a project (onboarding then finishes into Getting started). */
  onLater?: () => void;
}) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const joined = fleet.machines.filter((m) => m.status === "approved").length;
  const repos = useLoad((c) => c.call("repoList", {}, "repos"), [joined]);
  const reach = useLoad((c) => c.call("repositoryList", {}, "repositories"), []);
  const picked = useRepositoryChoice(reach.data);
  const { name, setName, repository, clash } = picked;
  const { projects, archived = [] } = useProjects();
  const [face, setFace] = useState(() => freshFace(projects.map((p) => p.avatar)));
  const [chosen, setChosen] = useState("");
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const desk = useWideWindow() && !standalone;
  useEffect(() => {
    const k = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  const list = repos.data?.items ?? [];
  const { hosts, first } = hostsOf(fleet.machines);
  // Yours once you choose, else a computer that has the repository checked out, else the first that can host.
  const has = list.find((r) => r.repo === picked.repo)?.machines ?? [];
  const near = hosts.find((m) => m.online && has.includes(m.id))?.id;
  const host = hosts.some((m) => m.id === chosen) ? chosen : (near ?? first);
  const computers = (repo: string) => {
    const ids = list.find((r) => r.repo === repo)?.machines ?? [];
    const on = fleet.machines.filter((m) => ids.includes(m.id));
    const off = on.length > 0 && !on.some((m) => m.online);
    return [...on.map((m) => m.name), ...(off ? ["offline"] : [])].join(" · ");
  };
  const create = async () => {
    setBusy(true);
    setFailed("");
    try {
      const r = await c.call(
        "projectCreate",
        {
          name: name.trim(),
          instructions: "",
          repository,
          makeRepository: picked.fresh.chosen,
          machines: [],
          coordinatorMachine: host,
          avatar: `${face.look}-${face.tone}`,
        },
        "project",
      );
      onCreated(r.project?.id ?? "");
    } catch (e) {
      setFailed(createFailed(e, repository));
    } finally {
      setBusy(false);
    }
  };
  const ready = !!name.trim() && !!host && !!repository && !clash && !busy;
  const nearest = !chosen && near ? fleet.machines.find((m) => m.id === near)?.name : undefined;
  const hint = clash
    ? `${repository} exists already. Choose it from the list, or use another name.`
    : repositoryHint(picked, nearest);
  const form = (
    <div className="npform" data-testid="new-project-sheet">
      <RepositoryPicker
        reach={reach}
        repo={picked.repo}
        onRepo={picked.onRepo}
        fresh={picked.fresh}
        computers={computers}
        usedBy={(id) => [...projects, ...archived].find((p) => p.id === id)?.name ?? ""}
        hint={hint}
        wrong={clash}
        start
      />
      <input
        className="npname"
        aria-label="Name"
        placeholder="Name"
        value={name}
        onChange={(e) => setName(e.target.value)}
        onKeyDown={(e) => e.key === "Enter" && ready && void create()}
        data-testid="project-name"
      />
      <ProjectFace
        look={face.look}
        tone={face.tone}
        onLook={(look) => setFace({ ...face, look })}
        onTone={(tone) => setFace({ ...face, tone })}
      />
      <Grp>
        <CoordinatorRow
          hosts={hosts}
          value={host}
          onChange={setChosen}
          onAdd={onAddMachine ?? onClose}
          computers={joined}
        />
      </Grp>
    </div>
  );
  const foot = (
    <div className="npfoot">
      <p className="err" data-testid="create-failed">
        {failed}
      </p>
      {desk && (
        <button type="button" className="mbtn lg" onClick={onClose} data-testid="new-project-close">
          Cancel
        </button>
      )}
      <button
        type="button"
        className={desk ? "mbtn pri lg" : "npcreate"}
        onClick={() => void create()}
        disabled={!ready}
        data-testid="sheet-primary"
      >
        {busy ? "Creating" : "Create"}
      </button>
    </div>
  );
  if (standalone)
    return (
      <div className="onb npsheet">
        {onLater && (
          <div className="onbhead">
            <span className="sp" />
            <button type="button" className="plainbtn" onClick={onLater} data-testid="skip">
              Skip
            </button>
          </div>
        )}
        <h1>New Project</h1>
        {form}
        {foot}
      </div>
    );
  return (
    <>
      <div className="mdim" onClick={onClose} onKeyDown={() => {}} />
      <div className="msheet npsheet" role="dialog" aria-label="New Project" aria-modal="true">
        <div className="sethead">
          {!desk && (
            <button
              type="button"
              className="gbtn glass"
              aria-label="Close"
              onClick={onClose}
              data-testid="new-project-close"
            >
              <Icon name="x" size="s" />
            </button>
          )}
          <b>New Project</b>
          <span />
        </div>
        {form}
        {foot}
      </div>
    </>
  );
}

/** What the repository means for the project, under its field. */
function repositoryHint(picked: { repo: string; fresh: { chosen: boolean } }, nearest?: string): string {
  if (picked.fresh.chosen) return "The GitHub App makes it, private, when you press Create.";
  if (!picked.repo) return "The project keeps its work and memory in one GitHub repository.";
  if (nearest) return `${nearest} already has this repository, so the coordinator runs there.`;
  return "The project keeps its work and memory here.";
}

/** Why Create failed, in words: the broker's own when no computer can take it, else by error code. */
export function createFailed(e: unknown, repository: string): string {
  if (!(e instanceof RequestError)) return "Couldn’t create the project";
  if (e.reason === "no_host" || e.reason === "away") return e.message;
  switch (e.code) {
    case "repository_taken":
      return `${repository} belongs to another project`;
    case "repository_exists":
      return `${repository} exists already: choose it from the list`;
    case "repository_unreachable":
      return `The GitHub App can’t push to ${repository}`;
    case "no_github_app":
      return "This broker has no GitHub App";
    default:
      return "Couldn’t create the project";
  }
}
