import type { EditorSession } from "@app/protocol";
import { type ReactNode, useCallback, useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { useLoad, useView } from "../../hooks/useClient.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { harnessName } from "../../lib/names.ts";
import { TreesPanel } from "./TreesPanel.tsx";
import { liveTrees, oldDaemonMachine, openTrees, pickMachine } from "./trees.ts";

/** VS Code full width on the agents' trees: a thread's own, or every unfinished one of the project on one computer.
 * The shell hands in the Thread panel, since a feature never shows another's screen. A phone shows the editor alone. */
export function EditorPage({
  project,
  thread,
  threadPanel,
}: {
  project: string;
  thread?: string;
  threadPanel: (id: string) => ReactNode;
}) {
  const wide = useWideWindow();
  const { projects } = useProjects();
  const name = projects.find((p) => p.id === project)?.name ?? "";
  const live = useView([`chat:${project}`], (c) => c.core.threads(project));
  const ids = live.map((t) => t.id).join(",");
  const raw = useLoad((c) => c.call("editorTreesGet", { project }, "editorTrees"), [project, ids]);
  const list = useLoad((c) => c.call("machineList", {}, "machines"), []);
  const lastRun = useView(thread ? [`thread:${thread}`] : [], (c) =>
    thread ? (c.core.thread(thread).runs.at(-1)?.machine ?? "") : "",
  );
  const editors = (list.data?.machines ?? []).filter((m) => m.editor && m.online && m.status === "approved");
  const trees = liveTrees(raw.data?.trees ?? [], live);
  const [asked, setAsked] = useState("");
  const [showFinished, setShowFinished] = useState(false);
  const [panel, setPanel] = useState<"trees" | "thread" | "">(thread ? "thread" : "trees");
  const [focus, setFocus] = useState(thread ?? "");
  const [session, setSession] = useState<EditorSession>();
  const onSession = useCallback((s: EditorSession | undefined) => setSession(s), []);
  // The project's computer could not list the trees (an older daemon): one thread's folder, or the project's.
  const old = raw.error !== "";
  const [legacy, setLegacy] = useState(false);
  const editorIds = editors.map((m) => m.id);
  const machine = old
    ? oldDaemonMachine(editorIds, thread, lastRun, asked)
    : pickMachine(trees, editorIds, thread, asked);
  const machineName = editors.find((m) => m.id === machine)?.name ?? "";
  // The trees opened stay as they were when the editor opened: a new thread does not restart it.
  const [opened, setOpened] = useState<{ on: string; threads: string[] }>();
  const want = openTrees(trees, machine, thread, showFinished);
  const on = `${machine}|${showFinished}`;
  if (raw.data && machine && want.length > 0 && opened?.on !== on) setOpened({ on, threads: want });
  const shown = opened?.on === on ? opened.threads : [];
  const frame = old ? (thread ? [thread] : legacy ? [] : undefined) : shown.length > 0 ? shown : undefined;
  const focused = trees.find((t) => t.thread === (focus || shown[0]));
  const holders = editors.filter((m) => trees.some((t) => t.machine === m.id));
  const agent = harnessName[focused?.harness ?? ""] ?? "The agent";
  const title = thread ? (trees.find((t) => t.thread === thread)?.title ?? "") : "Editor";
  return (
    <div className="edpage edfull" data-testid="editor-page">
      <Tbar
        title={title}
        sub={[name, machineName && `VS Code on ${machineName}`].filter(Boolean).join(" · ")}
        left={<Back to={thread ? `/t/${thread}` : `/p/${project}/files`} />}
        right={
          <span className="row edtools">
            {holders.length > 1 && !thread && (
              <select
                className="edmachine"
                aria-label="Computer"
                value={machine}
                onChange={(e) => setAsked(e.target.value)}
                data-testid="editor-machine"
              >
                {holders.map((m) => (
                  <option key={m.id} value={m.id}>
                    {m.name}
                  </option>
                ))}
              </select>
            )}
            {session && (
              <button
                type="button"
                className="mbtn"
                onClick={() => window.open(session.url, "_blank", "noopener,noreferrer")}
                data-testid="editor-new-tab"
              >
                Open in New Tab
              </button>
            )}
            {wide && (
              <>
                <button
                  type="button"
                  className={panel === "trees" ? "mbtn on" : "mbtn"}
                  aria-pressed={panel === "trees"}
                  onClick={() => setPanel(panel === "trees" ? "" : "trees")}
                  data-testid="toggle-trees"
                >
                  Trees
                </button>
                <button
                  type="button"
                  className={panel === "thread" ? "mbtn on" : "mbtn"}
                  aria-pressed={panel === "thread"}
                  onClick={() => setPanel(panel === "thread" ? "" : "thread")}
                  data-testid="toggle-thread"
                >
                  Thread
                </button>
              </>
            )}
          </span>
        }
      />
      {focused && (
        <div className={focused.active ? "edstate busy" : "edstate"} data-testid="editor-state">
          {focused.active
            ? `${agent} is working in “${focused.title}”: it is read-only until the turn ends.`
            : `${agent} is idle in “${focused.title}”: what you change is in its tree when its next turn starts.`}
        </div>
      )}
      {old && (
        <div className="edstate" data-testid="editor-old-host">
          {raw.error}
        </div>
      )}
      {session && !session.workspace && shown.length > 0 && (
        <div className="edstate" data-testid="editor-old-daemon">
          {machineName} runs an older daemon: it opened its folder, not the agents' trees. Update it to see
          them.
        </div>
      )}
      <div className="edbody">
        <div className="edmain">
          {machine && frame ? (
            <EditorFrame
              key={`${machine}:${frame.join(",")}`}
              machine={machine}
              project={project}
              threads={frame}
              onSession={onSession}
            />
          ) : (
            <div className="edframe-note l2" data-testid="editor-none">
              {old && !thread && machine ? (
                <button
                  type="button"
                  className="mbtn"
                  onClick={() => setLegacy(true)}
                  data-testid="editor-folder"
                >
                  Open the Project Folder on {machineName}
                </button>
              ) : (!raw.data && !old) || !list.data ? (
                "Looking for the agents' trees…"
              ) : thread ? (
                "This thread's work is on a computer that offers no editor, or is off."
              ) : (
                "No computer that offers an editor holds a tree of this project yet."
              )}
            </div>
          )}
        </div>
        {wide && panel === "trees" && (
          <TreesPanel
            trees={trees}
            machine={machine}
            machineName={machineName}
            focus={focused?.thread ?? ""}
            showFinished={showFinished}
            onFocus={setFocus}
            onMachine={(m) => editors.some((x) => x.id === m) && setAsked(m)}
            onShowFinished={setShowFinished}
          />
        )}
        {wide && panel === "thread" && focused && (
          <aside className="edpanel edthread mpane" data-testid="thread-panel">
            <PlaceContext.Provider value="pane">{threadPanel(focused.thread)}</PlaceContext.Provider>
          </aside>
        )}
      </div>
    </div>
  );
}
