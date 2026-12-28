import type { Machine } from "@app/protocol";

/** How a machine's row for a setting stands: yours to change, on its way, or not from here. */
export type Standing = "open" | "applying" | "offline" | "failed" | "local" | "locked";

/** What you chose, undefined where you never did, and what holds on the machine. */
export function editorOf({ settings }: Machine) {
  return { chosen: settings?.chosen?.editor, applied: settings?.applied?.editor ?? "off" };
}

export function standing(m: Machine): Standing {
  const s = m.settings;
  if (s?.locked) return "locked";
  if (s?.local.includes("editor")) return "local";
  const { chosen, applied } = editorOf(m);
  if (chosen === undefined || chosen === applied) return "open";
  if (!m.online) return "offline";
  return s?.errors.editor ? "failed" : "applying";
}

const editors: Record<string, string> = {
  off: "Off",
  "code-server": "code-server",
  "openvscode-server": "OpenVSCode Server",
  vscode: "VS Code",
};

export const editorName = (name: string) => editors[name] ?? name;
