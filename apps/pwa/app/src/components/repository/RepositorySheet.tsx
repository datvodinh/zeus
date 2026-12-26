import type { Project } from "@app/protocol";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { RepositoryPicker } from "./RepositoryPicker.tsx";
import type { Reachable } from "./search.ts";

export function RepositorySheet({ project, onClose }: { project: Project; onClose: () => void }) {
  const c = useClient();
  const { projects, archived = [], reload } = useProjects();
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
      reload();
      onClose();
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
