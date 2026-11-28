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

export const leaseLengths = [
  { value: "900", label: "15 min" },
  { value: "3600", label: "1 hour" },
  { value: "14400", label: "4 hours" },
  { value: "86400", label: "1 day" },
];

export function lengthLabel(s: number) {
  return (
    leaseLengths.find((l) => Number(l.value) === s)?.label ?? (s ? `${Math.round(s / 60)} min` : "1 hour")
  );
}
