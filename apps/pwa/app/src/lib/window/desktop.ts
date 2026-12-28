import type { DesktopVm, MachineVm } from "@app/client";
import { harnessName } from "../names.ts";

export function agentOf(d: DesktopVm): string {
  return d.driverHarness ? (harnessName[d.driverHarness] ?? d.driverHarness) : "An agent";
}

export function doingOn(d: DesktopVm): string {
  if (d.state === "off") return "Off";
  if (d.state === "booting") return "Starting";
  if (d.driver === "you") return "You have control";
  if (d.threadTitle) return d.threadTitle;
  return d.driver === "agent" ? `${agentOf(d)} is using it` : "Nothing running";
}

export function findDesktop(ds: DesktopVm[], id: string): DesktopVm | undefined {
  return ds.find((d) => d.id === id) ?? ds.find((d) => d.run !== "" && `run:${d.run}` === id);
}

export const realScreen = (ds: DesktopVm[], machine: string): DesktopVm | undefined =>
  ds.find((d) => d.kind === "host" && d.machine === machine);

export function locked(d: DesktopVm, ms: MachineVm[]): boolean {
  return d.kind === "host" && !ms.find((m) => m.id === d.machine)?.hostOn;
}

const rank = (d: DesktopVm) => (d.state === "ready" ? ({ agent: 0, you: 1 }[d.driver as string] ?? 2) : 3);

export function sortDesktops(ds: DesktopVm[]): DesktopVm[] {
  return ds.toSorted((a, b) => rank(a) - rank(b) || a.title.localeCompare(b.title));
}

export const machinePath = (id: string) => `/machines/${encodeURIComponent(id)}`;

export const desktopPath = (d: { machine: string; id: string }) =>
  `${machinePath(d.machine)}/desktops/${encodeURIComponent(d.id)}`;
