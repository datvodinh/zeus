import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { useView } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { useThreadEditor } from "./useThreadEditor.ts";

/** A thread's folder in VS Code on the worker its run is on, with the agent that edits the same folder named above
 * it, so the person knows whose changes appear under them. */
export function ThreadEditorScreen({ id }: { id: string }) {
  const tv = useView([`thread:${id}`], (c) => c.core.thread(id));
  const t = tv.thread;
  const on = useThreadEditor(tv);
  const run = tv.runs.at(-1);
  const harness = run?.harness || t?.harness || "";
  const agent = harnessName[harness] ?? harness;
  const working = t?.state === "working" && t.active;
  return (
    <div className="edpage">
      <Tbar
        title={t?.title ?? ""}
        sub={on ? `VS Code on ${on.name}` : "VS Code"}
        left={<Back to={`/t/${id}`} />}
      />
      {agent && (
        <div className="row edwhere" data-testid="editor-agent">
          {working ? `${agent} is editing here` : `${agent} edits here when the thread runs`}
        </div>
      )}
      {on && t && <EditorFrame key={on.id} machine={on.id} project={t.project} thread={id} />}
    </div>
  );
}
