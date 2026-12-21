import { RequestError } from "@app/client";
import { Icon } from "@app/ui";
import { useEffect, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import {
  type Choice,
  type Reachable,
  RepositoryGroup,
  slugOf,
} from "../../components/repository/RepositoryGroup.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { repoTitle } from "../../lib/repos.ts";
import { CoordinatorRow, hostsOf } from "./CoordinatorRow.tsx";
import { freshFace, ProjectFace } from "./ProjectFace.tsx";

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
  const [name, setName] = useState("");
  // The name a chosen repository filled in.
  const [filled, setFilled] = useState("");
  const [choice, setChoice] = useState<Choice>({ repo: "", make: false });
  const [owner, setOwner] = useState("");
  const { projects } = useProjects();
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
  const reachable = reach.data as Reachable | undefined;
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
          makeRepository: choice.make,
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
  const ready = !!name.trim() && !!host && !!repository && !busy;
  const form = (
    <div className="npform" data-testid="new-project-sheet">
      <input
        className="npname"
        aria-label="Name"
        placeholder="Name"
        value={name}
        onChange={(e) => setName(e.target.value)}
        onKeyDown={(e) => e.key === "Enter" && ready && void create()}
        data-testid="project-name"
        autoFocus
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
