export const kindName: Record<string, string> = {
  connection: "Connection",
  github_token: "GitHub",
  env_var: "Environment variable",
  ssh_key: "SSH key",
  login: "Login",
  secret: "Secret",
};

export const keyOf = (c: { kind: string; name: string; env: string }) => `${c.kind}:${c.name}:${c.env}`;
