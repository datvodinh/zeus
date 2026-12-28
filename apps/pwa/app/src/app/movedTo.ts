const places = {
  "/workers": "/machines",
  "/connections": "/machines/connections",
  "/credentials": "/machines/connections",
  "/machines/credentials": "/machines/connections",
  "/settings/agents": "/machines/agents",
};

export function movedTo(path: string): string | undefined {
  for (const [old, now] of Object.entries(places))
    if (`${path}/`.startsWith(`${old}/`))
      return now + path.slice(old.length).replace(/^\/connection(:|%3A)/i, "/");
  const runs = /^\/p\/([^/]+)\/coordinator$/.exec(path)?.[1];
  if (runs) return `/p/${runs}/settings/machines`;
  const project = /^\/p\/([^/]+)\/(outputs|library|artifacts)$/.exec(path)?.[1];
  return project && `/p/${project}/files`;
}
