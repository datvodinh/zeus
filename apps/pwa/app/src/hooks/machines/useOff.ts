import { useView } from "../useClient.ts";
import { useProjects } from "../useProjects.ts";

export function useHostOff(project: string): string {
  const host = useProjects().projects.find((p) => p.id === project)?.coordinatorMachine;
  return useView(
    ["fleet"],
    (c) => c.core.fleet().machines.find((m) => m.id === host && !m.online)?.name ?? "",
  );
}

export function useHostsOff(): string[] {
  return useView(["fleet"], (c) =>
    c.core
      .fleet()
      .machines.filter((m) => m.status !== "revoked" && !m.online && m.hostedProjects.length > 0)
      .map((m) => m.name),
  );
}

export const areOffline = (names: string[]) =>
  `${new Intl.ListFormat("en").format(names)} ${names.length === 1 ? "is" : "are"} offline`;
