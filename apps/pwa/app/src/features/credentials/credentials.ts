export const kindName: Record<string, string> = {
  connection: "Connection",
  github_token: "GitHub",
};

export const keyOf = (c: { kind: string; name: string }) => `${c.kind}:${c.name}`;
