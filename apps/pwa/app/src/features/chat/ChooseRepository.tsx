import type { Project } from "@app/protocol";
import { Button, Corner, Unfold } from "@app/ui";
import { useState } from "react";
import { flagProject } from "../../components/menu/rows.ts";
import { RepositorySheet } from "../../components/repository/RepositorySheet.tsx";
import { unfolding } from "../../hooks/page/useStickToBottom.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { repoLine } from "../../lib/repos.ts";

export function ChooseRepository({ project }: { project: Project }) {
  const c = useClient();
  const { reload } = useProjects();
  const [open, setOpen] = useState(false);
  const [closed, setClosed] = useState(false);
  const asks = !project.repository && !project.closed.includes("repository");
  const several = project.repos.length > 1;
  return (
    <>
      <Unfold open={asks && !closed}>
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
          <Corner
            does="close"
            onClick={(e) => {
              unfolding(e.currentTarget);
              setClosed(true);
              void flagProject(c, project, { close: "repository" }, reload).then(setClosed);
            }}
            testId="choose-repository-close"
          />
        </div>
      </Unfold>
      {open && <RepositorySheet project={project} onClose={() => setOpen(false)} />}
    </>
  );
}
