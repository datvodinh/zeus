import { useProjects } from "./useProjects.ts";

export const useProjectName = (id: string): string =>
  useProjects().projects.find((p) => p.id === id)?.name ?? "The project";
