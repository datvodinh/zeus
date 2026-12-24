import { EditorPage } from "../features/editor/index.ts";
import { ThreadScreen } from "../features/thread/index.ts";
import { useView } from "../hooks/useClient.ts";

/** The editor page, with a thread's conversation for its Thread panel. */
export const editorPage = (project: string, thread?: string) => (
  <EditorPage
    key={`${project}:${thread ?? ""}`}
    project={project}
    thread={thread}
    threadPanel={(id) => <ThreadScreen key={id} id={id} fixed />}
  />
);

/** A thread's editor, once the thread says which project it is. */
export function ThreadEditor({ id }: { id: string }) {
  const project = useView([`thread:${id}`], (c) => c.core.thread(id).thread?.project ?? "");
  return project ? editorPage(project, id) : null;
}
