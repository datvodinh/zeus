import type { Project } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { RepositoryPicker } from "../../components/repository/RepositoryPicker.tsx";
import type { Reachable } from "../../components/repository/search.ts";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { repoLine } from "../../lib/repos.ts";

/** The banner over the chat of a project made before a project had one repository. The project keeps
 * working as it did; the banner stays until you choose one, which the project then keeps. */
export function ChooseRepository({ project, onChosen }: { project: Project; onChosen: () => void }) {
  const [open, setOpen] = useState(false);
  if (project.repository) return null;
  const several = project.repos.length > 1;
  return (
    <div
      data-testid="choose-repository"
      style={{
        margin: "12px 16px 0",
        padding: "10px 14px",
        borderRadius: 10,
        background: "var(--bg3)",
        color: "var(--l2)",
      }}
    >
      {several ? (
        <>
          <b style={{ color: "var(--l1)", fontWeight: 600 }}>Choose one repository for {project.name}.</b> It
          names {project.repos.length}: {repoLine(project.repos)}. A project has one; the others can become
          projects of their own.
        </>
      ) : (
        <>
          <b style={{ color: "var(--l1)", fontWeight: 600 }}>Choose a repository for {project.name}.</b>{" "}
          Memory, schedules and files will be kept there.
          {project.repos.length === 0 && " This project has none yet."}
        </>
      )}
      <div className="row" style={{ marginTop: 8 }}>
        <button
          type="button"
          className="btn pri"
          onClick={() => setOpen(true)}
          data-testid="choose-repository-open"
        >
          Choose a Repository
        </button>
      </div>
      {open && (
        <Chooser
          project={project}
          onClose={() => setOpen(false)}
          onChosen={() => {
            setOpen(false);
            onChosen();
          }}
        />
      )}
    </div>
  );
}

function Chooser({
  project,
  onClose,
  onChosen,
}: {
  project: Project;
  onClose: () => void;
  onChosen: () => void;
}) {
  const c = useClient();
  const { projects, archived = [] } = useProjects();
  const reach = useLoad((c) => c.call("repositoryList", {}, "repositories"), []);
  const data = reach.data as Reachable | undefined;
  const first = data?.repositories.find((r) => !r.takenBy && project.repos.includes(r.name))?.name ?? "";
  const [choice, setChoice] = useState("");
  const repo = choice || first;
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState("");
  return (
    <Sheet title="Choose a Repository" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="choose-repository-sheet">
        <RepositoryPicker
          reach={reach}
          repo={repo}
          onRepo={setChoice}
          usedBy={(id) => [...projects, ...archived].find((p) => p.id === id)?.name ?? ""}
        />
        <p className="err" style={{ minHeight: 20, textAlign: "center" }}>
          {failed}
        </p>
        <SheetFoot
          onBack={onClose}
          primary={busy ? "Saving" : "Choose"}
          disabled={!repo}
          busy={busy}
          onPrimary={async () => {
            setBusy(true);
            setFailed("");
            try {
              // project.update writes every field as given: send the project as it is, with its repository.
              await c.request("projectUpdate", {
                id: project.id,
                name: project.name,
                instructions: project.instructions,
                repos: project.repos,
                sessionVisibility: project.sessionVisibility,
                icon: project.icon,
                color: project.color,
                avatar: "",
                repository: repo,
              });
              onChosen();
            } catch (e) {
              setFailed((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        />
      </div>
    </Sheet>
  );
}
