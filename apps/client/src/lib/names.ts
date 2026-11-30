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

/** A computer's system as it writes itself: "macOS", "Linux", "Windows". */
export const systemName = (os: string) =>
  ({ darwin: "macOS", macos: "macOS", linux: "Linux", windows: "Windows" })[os] ?? os;
