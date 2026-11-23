// App-wide contexts: the signed-in owner and the project list.
import type { AuthState, ThreadVm } from "@app/client";
import type { Project } from "@app/protocol";
import { createContext, useContext } from "react";
import { useView } from "./lib.tsx";

export const AuthContext = createContext<{ auth: AuthState; refresh: () => Promise<void> }>({
  auth: { setup: false, signedIn: false, name: "", providers: { email: true, github: false, apple: false } },
  refresh: async () => {},
});
export const useAuth = () => useContext(AuthContext);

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
