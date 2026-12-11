import { useEffect, useRef } from "react";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { match, navigate, usePath } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";

/** Whether a page belongs to a deleted project: its chat and Overview, or a thread the core no longer has. */
export function showsRemoved(path: string, project: string, threadKnown: (id: string) => boolean): boolean {
  if (path === `/p/${project}` || path.startsWith(`/p/${project}/`)) return true;
  const t = match("/t/:thread", path)?.thread ?? match("/t/:thread/takeover", path)?.thread;
  return !!t && !threadKnown(t);
}

/** When a project is deleted (here or on another device): the toast "<name> was deleted", and a page of it that is
 * open closes to Projects. */
export function useDeletedProjects() {
  const c = useClient();
  const path = usePath();
  const { projects, archived = [] } = useProjects();
  const known = useRef({ path, all: [...projects, ...archived] });
  useEffect(() => {
    known.current = { path, all: [...projects, ...archived] };
  });
  useEffect(
    () =>
      c.onRemoved((id) => {
        const { path, all } = known.current;
        const name = all.find((p) => p.id === id)?.name ?? "The project";
        toast(`${name} was deleted`);
        if (showsRemoved(path, id, (t) => !!c.core.thread(t).thread)) navigate("/", true);
      }),
    [c],
  );
}
