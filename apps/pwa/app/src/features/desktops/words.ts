import type { DesktopVm, MachineVm } from "@app/client";
import { harnessName } from "../../lib/names.ts";

/** The agent on a desktop, by its harness. */
export function agentOf(d: DesktopVm): string {
  return d.driverHarness ? (harnessName[d.driverHarness] ?? d.driverHarness) : "The agent";
}

/** Who drives a desktop, as the Screen grid, the desktop's page and the computer page say it. */
export function driverOf(d: DesktopVm): string {
  if (d.state === "off") return "Off";
  if (d.state === "booting") return "Booting";
  if (d.driver === "agent") return `${agentOf(d)} driving`;
  if (d.driver === "you") return "You’re in control";
  return "Nobody · ready";
}

/** Someone drives it now. */
export const driven = (d: DesktopVm) => d.state === "ready" && d.driver !== "none";

/** The desktop an id names; a run's key also finds the real screen lent to that run. */
export function findDesktop(ds: DesktopVm[], id: string): DesktopVm | undefined {
  return ds.find((d) => d.id === id) ?? ds.find((d) => d.run !== "" && `run:${d.run}` === id);
}

/** The real screen is locked until you turn it on for its computer. */
export function locked(d: DesktopVm, ms: MachineVm[]): boolean {
  return d.kind === "host" && !ms.find((m) => m.id === d.machine)?.hostOn;
}

const host = (d: DesktopVm) => (d.kind === "host" ? 0 : 1);
const rank = (d: DesktopVm) => (d.state === "ready" ? ({ agent: 0, you: 1 }[d.driver as string] ?? 2) : 3);

/** The real screen first, then agents driving, then yours, then the rest; then by title. */
export function sortDesktops(ds: DesktopVm[]): DesktopVm[] {
  return ds.toSorted((a, b) => host(a) - host(b) || rank(a) - rank(b) || a.title.localeCompare(b.title));
}

/** The address of a desktop's page. */
export const desktopPath = (d: { machine: string; id: string }) =>
  `/machines/${encodeURIComponent(d.machine)}/desktops/${encodeURIComponent(d.id)}`;
