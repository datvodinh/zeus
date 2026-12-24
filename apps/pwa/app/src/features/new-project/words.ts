import { type MachineVm, RequestError } from "@app/client";

export function hostsOf(machines: MachineVm[]): { hosts: MachineVm[]; first: string } {
  const hosts = machines.filter((m) => m.status === "approved" && m.canHost);
  return { hosts, first: (hosts.find((m) => m.online) ?? hosts[0])?.id ?? "" };
}

export function createFailed(e: unknown, repository: string): string {
  if (!(e instanceof RequestError)) return "Couldn’t start the project";
  if (e.reason === "no_host" || e.reason === "away") return e.message;
  switch (e.code) {
    case "repository_taken":
      return `${repository} belongs to another project`;
    case "repository_exists":
      return `${repository} already exists. Pick it under Code, or use another name.`;
    case "repository_unreachable":
      return `The GitHub App can’t push to ${repository}`;
    case "no_github_app":
      return "This broker has no GitHub App";
    default:
      return "Couldn’t start the project";
  }
}
