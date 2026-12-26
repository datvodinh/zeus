import type { Project } from "@app/protocol";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { RepositoryPicker } from "../../components/repository/RepositoryPicker.tsx";
import type { Reachable } from "../../components/repository/search.ts";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { repoLine } from "../../lib/repos.ts";

export function ChooseRepository({ project, onChosen }: { project: Project; onChosen: () => void }) {
  const [open, setOpen] = useState(false);
  if (project.repository) return null;
  const several = project.repos.length > 1;
  return (
    <div className="card askcard" data-testid="choose-repository">
      <div className="words">
        <div className="q">
          {several ? "Choose one repository" : "Choose a repository"} for {project.name}
        </div>
        <p className="t-sub t2">
          {several
            ? `It names ${project.repos.length}: ${repoLine(project.repos)}. A project has one, and the others can become projects of their own.`
            : "Memory, schedules and files are kept there."}
        </p>
      </div>
      <Button main wide onClick={() => setOpen(true)} testId="choose-repository-open">
        Choose a Repository
      </Button>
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
  const save = async () => {
    setBusy(true);
    setFailed("");
    try {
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
  };
  return (
    <Sheet
      title="Choose a Repository"
      onClose={onClose}
      tall
      testId="choose-repository-sheet"
      foot={
        <Button main wide disabled={!repo || busy} onClick={() => void save()} testId="sheet-primary">
          {busy ? "Saving" : "Choose"}
        </Button>
      }
    >
      <RepositoryPicker
        reach={reach}
        repo={repo}
        onRepo={setChoice}
        usedBy={(id) => [...projects, ...archived].find((p) => p.id === id)?.name ?? ""}
      />
      {failed && (
        <p className="note red" role="alert">
          {failed}
        </p>
      )}
    </Sheet>
  );
}
