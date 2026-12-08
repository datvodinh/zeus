import type { ThreadVm } from "@app/client";
import type { Project } from "@app/protocol";
import { createContext, useContext } from "react";
import { useView } from "./useClient.ts";

export interface ProjectsCtx {
  projects: Project[];
  reload: () => void;
}

export const ProjectsContext = createContext<ProjectsCtx>({ projects: [], reload: () => {} });

export const useProjects = () => useContext(ProjectsContext);

/** Every thread of every project (from the project chats). */
export function useAllThreads(): ThreadVm[] {
  const { projects } = useProjects();
  return useView(
    projects.map((p) => `chat:${p.id}`),
    (c) => projects.flatMap((p) => c.core.threads(p.id)),
  );
}

export function useWorkingThreads(): ThreadVm[] {
  return useAllThreads().filter((t) => t.state === "working");
}
