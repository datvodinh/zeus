// Projects (phone home): one card per project with a live strip of its working threads.
import type { Project } from "@app/protocol";
import { ProjectCard } from "@app/ui";
import type { ReactNode } from "react";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { projectMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { ThreadFace } from "../../components/thread/ThreadFace.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { ArchivedEntry } from "./archived/ArchivedEntry.tsx";
import { ProjectSearch } from "./ProjectSearch.tsx";

const day = 86_400_000;

/** The phone's Projects; `head` is what the shell puts above the cards (Getting started), `search` focuses the
 * search field under the title. */
export function ProjectsScreen({
  onNewProject,
  head,
  search,
}: {
  onNewProject: () => void;
  head?: ReactNode;
  search?: boolean;
}) {
  const { projects } = useProjects();
  const threads = useView(
    projects.map((p) => `chat:${p.id}`),
    (c) => Object.fromEntries(projects.map((p) => [p.id, c.core.threads(p.id)])),
  );
  return (
    <>
      <Tbar
        title="Projects"
        left={
          <Gb icon="person" label="Settings" onClick={() => navigate("/settings")} testId="open-settings" />
        }
        right={<Gb icon="plus" label="New Project" onClick={onNewProject} testId="new-project-phone" />}
      />
      <div className="col vs" style={{ gap: 12, padding: "0 16px 120px" }} data-testid="projects">
        <ProjectSearch focus={search}>
          {head}
          {projects.map((p) => {
            const ts = threads[p.id] ?? [];
            const live = ts.filter((t) => t.state === "working");
            const needs = ts.filter((t) => t.state === "needs_you").length;
            const doneToday = ts.filter((t) => t.state === "done" && Date.now() - t.updatedMs < day).length;
            const status =
              [live.length && `${live.length} working`, needs && `${needs} needs you`]
                .filter(Boolean)
                .join(" · ") || (doneToday ? `${doneToday} done today` : "Idle");
            return (
              <Held key={p.id} p={p}>
                <ProjectCard
                  name={p.name}
                  needsYou={needs}
                  status={status}
                  strip={live.slice(0, 3).map((t) => <ThreadFace key={t.id} thread={t} />)}
                  onClick={() => navigate(`/p/${p.id}`)}
                />
              </Held>
            );
          })}
          <ArchivedEntry />
        </ProjectSearch>
      </div>
    </>
  );
}

/** A project's card with the hold menu: Pin, Mute, Archive. */
function Held({ p, children }: { p: Project; children: ReactNode }) {
  const c = useClient();
  const { reload } = useProjects();
  const hold = useHold(() => projectMenu(c, p, reload));
  return (
    <div {...hold} data-testid="project-hold">
      {children}
    </div>
  );
}
