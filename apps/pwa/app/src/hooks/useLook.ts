import { type Look, lookOf } from "@app/ui";
import { useProjects } from "./useProjects.ts";

export function useLook(project: string): Look {
  const { projects, archived = [] } = useProjects();
  const p = projects.find((x) => x.id === project) ?? archived.find((x) => x.id === project);
  return lookOf(project, p?.avatar ?? "");
}
