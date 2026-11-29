export const kindName: Record<string, string> = {
  claude_token: "Claude subscription",
  github_token: "GitHub",
  api_key: "API key",
  env_var: "Environment variable",
  ssh_key: "SSH key",
  login: "Login",
  secret: "Secret",
};

export const keyOf = (c: { kind: string; name: string; env: string }) => `${c.kind}:${c.name}:${c.env}`;
