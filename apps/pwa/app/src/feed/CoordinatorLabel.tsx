import { MochiAvatar } from "../components/mochi/Avatar.tsx";
import { useProjects } from "../hooks/useProjects.ts";

/** Who a coordinator's bubble is from (design system 70): the project's Mochi at 20 on the page color and its name
 * in the text color, on top of the words. The thread's own posts carry the thread's label, yours are the accent. */
export function CoordinatorLabel({ project, name = "Coordinator" }: { project: string; name?: string }) {
  const { projects } = useProjects();
  return (
    <div className="cbub-label from-coord" data-testid="coordinator-label">
      <MochiAvatar id={project} avatar={projects.find((p) => p.id === project)?.avatar} size={20} />
      <b>{name}</b>
    </div>
  );
}
