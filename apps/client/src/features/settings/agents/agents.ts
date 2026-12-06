export const providerOf = (h: string, model = "") =>
  ({
    "claude-code": "anthropic",
    codex: "openai",
    "gemini-cli": "google",
    "grok-build": "xai",
    "computer-use": "anthropic",
  })[h] ?? (model.includes("/") ? (model.split("/")[0] ?? "") : "openrouter");

export const harnessList = ["claude-code", "codex", "opencode", "computer-use", "gemini-cli", "grok-build"];
