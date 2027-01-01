import type { Project } from "@app/protocol";
import { Button, Row, Rows, Sheet } from "@app/ui";
import { useState } from "react";
import { projectFields } from "../../../components/machines/machineAccess.ts";
import { RepositoryPicker } from "../../../components/repository/RepositoryPicker.tsx";
import type { Reachable } from "../../../components/repository/search.ts";
import { useClient, useLoad } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";

/** The repositories beside its own that a project's agents may read, private submodules above all. */
export function Reads({ p }: { p: Project }) {
  const c = useClient();
  const { reload } = useProjects();
  const [adding, setAdding] = useState(false);
  const remove = (repo: string) =>
    void c
      .request("projectUpdate", { ...projectFields(p), removeReadable: [repo] })
      .then(reload, (e: Error) => toast(e.message));
  return (
    <>
      <p className="note">Agents can read these, private submodules too. They push only to {p.repository}.</p>
      <Rows testId="project-readable">
        {p.readableRepositories.map((repo) => (
          <Row
            key={repo}
            label={repo}
            right={
              <Button onClick={() => remove(repo)} label={`Remove ${repo}`}>
                Remove
              </Button>
            }
            testId="readable-repository"
          />
        ))}
        <Row label="Add a repository" go onClick={() => setAdding(true)} testId="readable-add" />
      </Rows>
      {adding && <AddSheet p={p} onClose={() => setAdding(false)} />}
    </>
  );
}

function AddSheet({ p, onClose }: { p: Project; onClose: () => void }) {
  const c = useClient();
  const { reload } = useProjects();
  const reach = useLoad((x) => x.call("repositoryList", {}, "repositories"), []);
  const [repo, setRepo] = useState("");
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState("");
  const add = async () => {
    setBusy(true);
    setFailed("");
    try {
      const { result } = await c.request("projectUpdate", { ...projectFields(p), addReadable: [repo] });
      const now = result.case === "project" ? result.value.project : undefined;
      // A machine with an older daemon keeps the project and does not know the field.
      if (!now?.readableRepositories.includes(repo.toLowerCase()))
        throw new Error("Update the machine that runs this project, then add it again.");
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
      title="Add a Repository to Read"
      onClose={onClose}
      tall
      testId="readable-sheet"
      foot={
        <Button main wide disabled={!repo || busy} onClick={() => void add()} testId="sheet-primary">
          {busy ? "Adding" : "Add"}
        </Button>
      }
    >
      <RepositoryPicker
        reach={{ ...reach, data: readable(reach.data, p) }}
        repo={repo}
        onRepo={setRepo}
        usedBy={() => ""}
      />
      {failed && (
        <p className="note red" role="alert">
          {failed}
        </p>
      )}
    </Sheet>
  );
}

/** What is left to add: another project's repository can be read too, so none is marked as taken. */
function readable(reach: Reachable | undefined, p: Project): Reachable | undefined {
  const has = new Set([p.repository, ...p.readableRepositories]);
  return (
    reach && {
      ...reach,
      repositories: reach.repositories
        .filter((r) => !has.has(r.name.toLowerCase()))
        .map((r) => ({ name: r.name, private: r.private, takenBy: "" })),
    }
  );
}
