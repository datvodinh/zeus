// Projects (phone home): one card per project with a live strip of its working threads.
import { ProjectCard } from "@app/ui";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { ThreadFace } from "../../components/thread/ThreadFace.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";

const day = 86_400_000;

export function ProjectsScreen({ onNewProject }: { onNewProject: () => void }) {
  const { projects } = useProjects();
  const threads = useView(
    projects.map((p) => `chat:${p.id}`),
    (c) => Object.fromEntries(projects.map((p) => [p.id, c.core.threads(p.id)])),
  );
  return (
    <>
      <Tbar
        large
        title="Projects"
        left={
          <Gb icon="person" label="Settings" onClick={() => navigate("/settings")} testId="open-settings" />
        }
        right={<Gb icon="plus" label="New Project" onClick={onNewProject} testId="new-project-phone" />}
      />
      <div className="col vs" style={{ gap: 12, padding: "0 16px 120px" }} data-testid="projects">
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
            <ProjectCard
              key={p.id}
              name={p.name}
              needsYou={needs}
              status={status}
              strip={live.slice(0, 3).map((t) => <ThreadFace key={t.id} thread={t} />)}
              onClick={() => navigate(`/p/${p.id}`)}
            />
          );
        })}
      </div>
    </>
  );
}
