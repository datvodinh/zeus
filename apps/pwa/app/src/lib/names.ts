export const envWord: Record<string, string> = { dev: "Dev", staging: "Staging", prod: "Prod" };

export const envLong: Record<string, string> = { dev: "Development", staging: "Staging", prod: "Production" };

export const harnessName: Record<string, string> = {
  "claude-code": "Claude Code",
  codex: "Codex",
  opencode: "OpenCode",
  "computer-use": "Computer Use",
  "gemini-cli": "Gemini CLI",
  "grok-build": "Grok Build",
  script: "Script",
};

/** Harnesses whose CLI lists its models. */
export const listedHarnesses = new Set(["claude-code", "codex", "opencode", "gemini-cli", "grok-build"]);

/** The agents a thread can be put on, in the picker's order (design system 59). */
export const pickHarnesses = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli"];

/** The agents that can host the coordinator. */
export const hostHarnesses = ["claude-code", "codex", "opencode"];

/** A computer's system as it writes itself: "macOS", "Linux", "Windows". */
export const systemName = (os: string) =>
  ({ darwin: "macOS", macos: "macOS", linux: "Linux", windows: "Windows" })[os] ?? os;
