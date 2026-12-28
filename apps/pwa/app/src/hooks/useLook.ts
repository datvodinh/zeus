import { type Look, lookOf } from "@app/ui";
import { useProjects } from "./useProjects.ts";

/** What no project owns: a machine, and the app itself. */
export const clearLook: Look = { hat: "classic", color: "clear", item: "" };

export function useLooks(): (project: string) => Look {
  const { projects, archived = [] } = useProjects();
  return (project) => {
    const p = projects.find((x) => x.id === project) ?? archived.find((x) => x.id === project);
    return lookOf(project, p?.avatar ?? "");
  };
}

export const useLook = (project: string): Look => useLooks()(project);
