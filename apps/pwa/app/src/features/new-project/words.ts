import { type MachineVm, RequestError } from "@app/client";
import { because, whyOf } from "../../lib/why.ts";

export function hostsOf(machines: MachineVm[]): { hosts: MachineVm[]; first: string } {
  const hosts = machines.filter((m) => m.status === "approved" && m.canHost);
  return { hosts, first: (hosts.find((m) => m.online) ?? hosts[0])?.id ?? "" };
}

export function createFailed(e: unknown, repository: string): string {
  if (e instanceof RequestError) {
    if (e.reason === "no_host" || e.reason === "away") return whyOf(e);
    if (e.code === "repository_taken") return `${repository} belongs to another project`;
    if (e.code === "repository_exists")
      return `${repository} already exists. Pick it under Code, or use another name.`;
    if (e.code === "no_github_app") return "This broker has no GitHub App";
  }
  return because("Couldn’t start the project", e);
}
