export const commands: Record<string, string> = {
  "claude-code": "claude",
  codex: "codex login",
  opencode: "opencode auth login",
  "grok-build": "grok login",
};

export const keys: Record<string, string> = {
  "gemini-cli": "GEMINI_API_KEY",
  "computer-use": "ANTHROPIC_API_KEY",
};

export const signsIn = (harness: string) => harness in commands || harness in keys;
