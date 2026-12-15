import { Icon } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useState } from "react";
import { useConnection } from "../../hooks/useClient.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { FirstRun } from "./FirstRun.tsx";
import { MacSidebar } from "./MacSidebar.tsx";
import { Palette } from "./Palette.tsx";
import { PaneEdge } from "./PaneEdge.tsx";
import { clampPane, lastProject, paneWidth, setLastProject, setPaneOpen, setPaneWidth } from "./pane.ts";
import { usePaneMove } from "./paneMove.ts";
import { useMacRoute } from "./routes.tsx";

/**
 * The wide window as the Mac app's (mac-spec v1.1, The window): the sidebar, the main column, and the pane on the
 * right for the project's Overview and its threads. The main column is a project's chat, Inbox, Schedules or
 * Machines; what the iPhone pushes over the chat opens in the pane beside it. Settings opens over the window as its
 * own, and Search as the Command K palette. Under 1100 wide with the pane open, the sidebar tucks away.
 */
export function MacShell({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const conn = useConnection();
  const [searching, setSearching] = useState(false);
  const [sideShown, setSideShown] = useState(false);
  const [paneW, setPaneW] = useState(paneWidth);
  const [dragging, setDragging] = useState(false);
  const [winW, setWinW] = useState(() => window.innerWidth);
  useEffect(() => {
    const resized = () => setWinW(window.innerWidth);
    window.addEventListener("resize", resized);
    return () => window.removeEventListener("resize", resized);
  }, []);
  const fit = (w: number) => clampPane(w, winW, winW >= 1100 ? 306 : 0);
  const fallback = projects.find((p) => p.id === lastProject())?.id ?? projects[0]?.id;
  const r = useMacRoute(path, fallback);
  useEffect(() => {
    if (r.project) setLastProject(r.project);
  }, [r.project]);
  useEffect(() => {
    if (r.project && r.chat) setPaneOpen(!!r.pane);
  }, [r.project, r.chat, r.pane]);
  useEffect(() => {
    if (path === "/search") setSearching(true);
  }, [path]);
  // Command K opens the palette anywhere.
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setSearching((s) => !s);
      }
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, []);
  const { moving, from } = usePaneMove(path, !!r.pane);
  const left = useMacRoute(from ?? path, fallback);
  const pane = r.pane ?? (moving === "out" ? left.pane : undefined);
  const main: ReactNode = r.main ?? (projects.length === 0 ? <FirstRun onNewProject={onNewProject} /> : null);
  return (
    <div
      className="mac"
      data-pane={pane ? "open" : undefined}
      data-moving={moving}
      data-side={sideShown ? "shown" : undefined}
      data-focus={r.focus ? "" : undefined}
      data-resizing={dragging ? "" : undefined}
      style={{ "--pane-w": `${fit(paneW)}px` } as CSSProperties}
      data-testid="mac-window"
    >
      <MacSidebar
        path={path}
        project={r.chat ? r.project : undefined}
        onNewProject={onNewProject}
        onSearch={() => setSearching(true)}
      />
      <main className="mmain" data-testid="main">
        {r.pane && (
          <button
            type="button"
            className="gbtn glass show-side"
            aria-label="Show Sidebar"
            onClick={() => setSideShown(!sideShown)}
            data-testid="show-sidebar"
          >
            <Icon name="sidebar" size="s" />
          </button>
        )}
        {conn === "offline" && (
          <p className="offline-line" data-testid="offline">
            Reconnecting…
          </p>
        )}
        <PlaceContext.Provider value="main">{main}</PlaceContext.Provider>
      </main>
      {pane && (
        <aside className="mpane" data-testid="pane" inert={!r.pane}>
          <PlaceContext.Provider value="pane">{pane}</PlaceContext.Provider>
        </aside>
      )}
      {r.pane && (
        <PaneEdge
          width={fit(paneW)}
          onDrag={(w) => {
            setDragging(true);
            setPaneW(fit(w));
          }}
          onDone={(w) => {
            setDragging(false);
            setPaneW(fit(w));
            setPaneWidth(fit(w));
          }}
        />
      )}
      {r.over && <PlaceContext.Provider value="main">{r.over}</PlaceContext.Provider>}
      {searching && (
        <Palette
          onClose={() => {
            setSearching(false);
            if (path === "/search") navigate(r.project ? `/p/${r.project}` : "/", true);
          }}
        />
      )}
    </div>
  );
}
