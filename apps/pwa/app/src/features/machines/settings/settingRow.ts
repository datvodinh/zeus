import type { Machine } from "@app/protocol";

/** The settings the page changes, by the names a daemon uses for them. */
export type Setting = "editor" | "desktops" | "idle";

/** How a machine's row for a setting stands: yours to change, on its way, or not from here. */
export type Standing = "open" | "applying" | "offline" | "failed" | "local" | "locked";

/** What you chose for a setting, undefined where you never did, and what holds on the machine. */
export function values(m: Machine, key: Setting) {
  const { chosen, applied } = m.settings ?? {};
  switch (key) {
    case "editor":
      return { chosen: chosen?.editor, applied: applied?.editor ?? "off" };
    case "desktops":
      return { chosen: chosen?.desktops, applied: applied?.desktops ?? false };
    case "idle":
      return { chosen: chosen?.idleMinutes, applied: applied?.idleMinutes ?? 10 };
  }
}

export function standing(m: Machine, key: Setting): Standing {
  const s = m.settings;
  if (s?.locked) return "locked";
  if (s?.local.includes(key)) return "local";
  const { chosen, applied } = values(m, key);
  if (chosen === undefined || chosen === applied) return "open";
  if (!m.online) return "offline";
  return s?.errors[key] ? "failed" : "applying";
}

const editors: Record<string, string> = {
  off: "Off",
  "code-server": "code-server",
  "openvscode-server": "OpenVSCode Server",
  vscode: "VS Code",
};

export const editorName = (name: string) => editors[name] ?? name;

export const idleTimes = [5, 10, 30, 60];

export const idleName = (minutes: number) => (minutes === 60 ? "After 1 hour" : `After ${minutes} min`);
