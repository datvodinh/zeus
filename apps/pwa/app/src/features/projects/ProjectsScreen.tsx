import { Button } from "@app/ui";
import type { ReactNode } from "react";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { projectMenu } from "../../components/menu/rows.ts";
import { ProjectPeek } from "../../feed/ProjectPeek.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { ArchivedEntry } from "./archived/ArchivedEntry.tsx";
import { ProjectRow } from "./ProjectRow.tsx";

export function ProjectsScreen({ onNewProject, head }: { onNewProject: () => void; head?: ReactNode }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  return (
    <Page
      kind="list"
      tab
      title="Projects"
      testId="projects"
      right={<NavButton icon="plus" label="New Project" onClick={onNewProject} testId="new-project-phone" />}
    >
      {projects.length === 0 && (
        <Nothing words="Start your first project" item="bulb" mood="hello" testId="projects-empty">
          <Button main onClick={onNewProject}>
            New Project
          </Button>
        </Nothing>
      )}
      {head}
      {projects.map((p) => (
        <ProjectRow
          key={p.id}
          p={p}
          menu={() => ({
            ...projectMenu(c, p, reload),
            peek: (
              <ProjectPeek p={p}>
                <ProjectRow p={p} menu={() => null} testId="held-project" />
              </ProjectPeek>
            ),
          })}
          onOpen={() => navigate(`/p/${p.id}`)}
          testId="project-card"
        />
      ))}
      <ArchivedEntry />
    </Page>
  );
}
