export const harnessName: Record<string, string> = {
  "claude-code": "Claude Code",
  codex: "Codex",
  opencode: "OpenCode",
  "computer-use": "Computer Use",
  "gemini-cli": "Gemini CLI",
  "grok-build": "Grok Build",
  script: "Script",
};

const logins: Record<string, string> = {
  codex: "ChatGPT",
  opencode: "ChatGPT in OpenCode",
  "claude-code": "Claude",
  "gemini-cli": "Google",
  "grok-build": "Grok",
};

export const loginName = (h: string): string => logins[h] ?? harnessName[h] ?? h;

export const loginSite = (h: string): string => loginName(h === "opencode" ? "codex" : h);

export function planName(plan: string): string {
  const words = plan.split("_").filter(Boolean);
  const kind = ["business", "enterprise"].find((k) => words.includes(k));
  return (kind ? [kind] : words).map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join(" ");
}

/** Harnesses whose CLI lists its models. */
export const listedHarnesses = new Set(["claude-code", "codex", "opencode", "gemini-cli", "grok-build"]);

/** The agents a thread can be put on, in the picker's order. */
export const pickHarnesses = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli"];

/** The agents that can host the coordinator. */
export const hostHarnesses = ["claude-code", "codex", "opencode"];

/** A computer's system as it writes itself: "macOS", "Linux", "Windows". */
export const systemName = (os: string) =>
  ({ darwin: "macOS", macos: "macOS", linux: "Linux", windows: "Windows" })[os] ?? os;
