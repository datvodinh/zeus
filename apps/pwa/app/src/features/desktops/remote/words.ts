import type { Machine, RemoteDesktop } from "@app/protocol";
import { age } from "../../../lib/format.ts";
import { systemName } from "../../../lib/names.ts";
import { machinePath } from "../../../lib/window/desktop.ts";

/** The address of a computer's remote desktop. */
export const remotePath = (machine: string) => `${machinePath(machine)}/remote`;

/** The remote desktop's line on the computer's page: who has it, or whether it can be opened. */
export function remoteLine(r: RemoteDesktop): string {
  if (r.state === "unavailable") return r.reason === "away" ? "Offline" : "Could not connect last time";
  if (r.driver === "you") return "You have control";
  if (r.viewers > 0) return r.viewers === 1 ? "Open in 1 app" : `Open in ${r.viewers} apps`;
  return "Ready";
}

export function stillLine(ms: number, now: number): string {
  if (!ms) return "";
  const a = age(ms, now);
  return a === "now" ? "Picture from just now" : `Picture from ${a} ago`;
}

export const codecName: Record<string, string> = { h264: "H.264", hevc: "HEVC" };

/** Why a remote desktop does not show, in what the person can do about it. `reason` is the view's own. */
export function cannot(m: Machine, reason: string, message: string): { title: string; text: string } {
  const r = m.screen?.remote;
  if (reason === "away" || !m.online)
    return { title: `${m.name} is offline`, text: "Open it again when it is back." };
  if (reason === "off" || r?.state === "off")
    return { title: "Remote Desktop is off", text: `Turn it on on the page of ${m.name}.` };
  if (reason === "helper" || !r)
    return {
      title: `${m.name} can’t share its screen`,
      text: `${__PRODUCT__} runs there without its screen helper.`,
    };
  if (reason === "media")
    return {
      title: "The server has no remote desktop",
      text: "Its administrator sets REMOTE_DESKTOP=on in the server’s .env, then runs mise run configure.",
    };
  if (reason === "browser")
    return { title: "This app can’t show video", text: "Open this page in a browser." };
  if (r.state === "allow") return { title: allowTitle(m), text: allowSteps(m) };
  if (reason === "ports")
    return {
      title: `Can’t reach ${m.name}`,
      text: "No picture came in 10 seconds. The server’s media ports may be closed: its administrator runs mise run doctor.",
    };
  return { title: `Can’t open ${m.name}`, text: message };
}

/** What a computer that has not sent its first picture waits for: a Mac asks its owner first. */
export const allowSteps = (m: Machine) =>
  systemName(m.os) === "macOS"
    ? "On the machine, open System Settings › Privacy & Security and allow it under Screen & System Audio Recording and Accessibility."
    : "Sign in on the machine and leave its screen on. Its first picture can take half a minute.";

export const allowTitle = (m: Machine) =>
  systemName(m.os) === "macOS" ? `Allow it on ${m.name}` : `Waiting for ${m.name}’s screen`;
