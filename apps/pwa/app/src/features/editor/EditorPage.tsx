import type { EditorSession } from "@app/protocol";
import { Button } from "@app/ui";
import { type MouseEvent, type ReactNode, useCallback, useState } from "react";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { harnessName } from "../../lib/names.ts";
import { backTo } from "../../lib/router.ts";
import { TreesPanel } from "./TreesPanel.tsx";
import { useTrees } from "./useTrees.ts";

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
  const at = useTrees(project, thread);
  const { machine, machineName, trees, shown, holders } = at;
  const [panel, setPanel] = useState<"trees" | "thread" | "">(thread ? "thread" : "trees");
  const [focus, setFocus] = useState(thread ?? "");
  const [session, setSession] = useState<EditorSession>();
  const onSession = useCallback((s: EditorSession | undefined) => setSession(s), []);
  const focused = trees.find((t) => t.thread === (focus || shown[0]));
  const agent = harnessName[focused?.harness ?? ""] ?? "The agent";
  const several = holders.length > 1 && !thread;
  const pickMachine = (e: MouseEvent<HTMLElement>) => {
    if (!toggles(e.currentTarget)) return;
    openMenu({
      from: e.currentTarget,
      label: "Machine",
      items: holders.map((m) => ({ label: m.name, on: m.id === machine, onSelect: () => at.ask(m.id) })),
    });
  };
  const flip = (to: "trees" | "thread") => setPanel(panel === to ? "" : to);
  const words = focused
    ? focused.active
      ? `${agent} is working in “${focused.title}”. It is read-only until the turn ends.`
      : `${agent} is idle in “${focused.title}”. What you change is there when its next turn starts.`
    : "";
  const older = !!session && !session.workspace && shown.length > 0;
  return (
    <Page
      kind="free"
      className="in-editor"
      testId="editor-page"
      title={thread ? (trees.find((t) => t.thread === thread)?.title ?? "Editor") : "Editor"}
      sub={machineName && `VS Code on ${machineName}`}
      capsule
      onTitle={several ? pickMachine : undefined}
      titleLabel={several ? "Machine" : undefined}
      titleTestId={several ? "editor-machine" : undefined}
      back={backTo(thread ? `/t/${thread}` : `/p/${project}/files`)}
      right={
        <>
          {session && (
            <NavButton
              icon="window"
              label="Open in New Tab"
              onClick={() => window.open(session.url, "_blank", "noopener,noreferrer")}
              testId="editor-new-tab"
            />
          )}
          {wide && (
            <>
              <NavButton
                icon="flow"
                label="Agents’ trees"
                on={panel === "trees"}
                onClick={() => flip("trees")}
                testId="toggle-trees"
              />
              <NavButton
                icon="chat"
                label="Thread"
                on={panel === "thread"}
                onClick={() => flip("thread")}
                testId="toggle-thread"
              />
            </>
          )}
        </>
      }
    >
      <div className="edits">
        <div className="edit-main">
          {words && (
            <p className="edit-state t-sub t2" data-busy={focused?.active} data-testid="editor-state">
              {words}
            </p>
          )}
          {at.old && (
            <p className="edit-state t-sub t2" data-testid="editor-old-host">
              {at.old}
            </p>
          )}
          {older && (
            <p className="edit-state t-sub t2" data-testid="editor-old-daemon">
              {machineName} runs an older daemon, so it opened its folder and not the agents’ trees. Update it
              to see them.
            </p>
          )}
          {machine && at.opens ? (
            <EditorFrame
              key={`${machine}:${at.opens.join(",")}`}
              machine={machine}
              project={project}
              threads={at.opens}
              onSession={onSession}
            />
          ) : (
            <div className="edit-note" data-testid="editor-none">
              {at.old && !thread && machine ? (
                <Button onClick={at.openFolder} testId="editor-folder">
                  Open the Project Folder on {machineName}
                </Button>
              ) : (
                <p className="t2">{none(at.looking, !!thread)}</p>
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
            showFinished={at.showFinished}
            onFocus={setFocus}
            onMachine={at.ask}
            onShowFinished={at.setShowFinished}
          />
        )}
        {wide && panel === "thread" && focused && (
          <aside className="edit-side panel slim" data-testid="thread-panel">
            <PlaceContext.Provider value="pane">{threadPanel(focused.thread)}</PlaceContext.Provider>
          </aside>
        )}
      </div>
    </Page>
  );
}

function none(looking: boolean, thread: boolean): string {
  if (looking) return "Looking for the agents’ trees";
  if (thread) return "This thread’s work is on a machine that offers no editor, or is off.";
  return "No machine that offers an editor holds a tree of this project yet.";
}
