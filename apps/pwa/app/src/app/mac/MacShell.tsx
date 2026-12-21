import { Icon } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useState } from "react";
import { GettingStarted } from "../../features/getting-started/index.ts";
import { useConnection } from "../../hooks/useClient.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { paneArrowKeys } from "../../lib/arrowKeys.ts";
import { navigate } from "../../lib/router.ts";
import { FirstRun } from "./FirstRun.tsx";
import { useDeskKeys } from "./keys.ts";
import { MacSidebar } from "./MacSidebar.tsx";
import { Palette } from "./Palette.tsx";
import { PaneEdge } from "./PaneEdge.tsx";
import { clampPane, lastProject, paneWidth, setLastProject, setPaneOpen, setPaneWidth } from "./pane.ts";
import { usePaneMove } from "./paneMove.ts";
import { useMacRoute } from "./routes.tsx";
import { clampSide, setSideHidden, setSideWidth, sideHidden, sideWidth } from "./side.ts";
import { useWindowTitle } from "./title.ts";

/** The wide window as the Mac app's (design system 03, The Mac's window): the sidebar, the main column, and the pane
 * for what the iPhone pushes over the chat. Under 1000 wide with the pane open the sidebar tucks away. */
export function MacShell({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const conn = useConnection();
  const [searching, setSearching] = useState(false);
  const [sideShown, setSideShown] = useState(false);
  const [paneW, setPaneW] = useState(paneWidth);
  const [sideW, setSideW] = useState(sideWidth);
  const [hidden, setHidden] = useState(sideHidden);
  const [dragging, setDragging] = useState<"pane" | "side">();
  const [winW, setWinW] = useState(() => window.innerWidth);
  useEffect(() => {
    const resized = () => setWinW(window.innerWidth);
    window.addEventListener("resize", resized);
    return () => window.removeEventListener("resize", resized);
  }, []);
  const fallback = projects.find((p) => p.id === lastProject())?.id ?? projects[0]?.id;
  const start = <GettingStarted onNewProject={onNewProject} />;
  const r = useMacRoute(path, fallback, start);
  useWindowTitle(r.chat ? projects.find((p) => p.id === r.project)?.name : undefined);
  useEffect(() => {
    if (r.project) setLastProject(r.project);
  }, [r.project]);
  useEffect(() => {
    if (r.project && r.chat) setPaneOpen(!!r.pane);
  }, [r.project, r.chat, r.pane]);
  useEffect(() => {
    if (path === "/search") setSearching(true);
  }, [path]);
  const { moving, from } = usePaneMove(path, !!r.pane);
  const left = useMacRoute(from ?? path, fallback, start);
  const pane = r.pane ?? (moving === "out" ? left.pane : undefined);
  // Under 1000 wide with the pane open the sidebar is tucked away, and its button slides it over the chat.
  const tucked = winW < 1000 && !!pane;
  const fit = (w: number) => clampPane(w, winW, tucked || hidden ? 0 : sideW);
  const toggleSide = () => {
    if (tucked) return setSideShown((s) => !s);
    setSideHidden(!hidden);
    setHidden(!hidden);
  };
  useDeskKeys({
    projects: projects.map((p) => p.id),
    project: r.chat ? r.project : undefined,
    onSearch: () => setSearching((s) => !s),
    onSidebar: toggleSide,
  });
  const side = tucked ? (sideShown ? "shown" : undefined) : hidden ? "hidden" : undefined;
  const main: ReactNode =
    r.main ?? (projects.length === 0 ? <FirstRun onNewProject={onNewProject} start={start} /> : null);
  return (
    <div
      className="mac"
      data-pane={pane ? "open" : undefined}
      data-moving={moving}
      data-side={side}
      data-focus={r.focus ? "" : undefined}
      data-resizing={dragging}
      style={
        {
          "--pane-w": `${fit(paneW)}px`,
          ...(side !== "hidden" && { "--side-w": `${sideW}px` }),
        } as CSSProperties
      }
      data-testid="mac-window"
    >
      <MacSidebar
        path={path}
        project={r.chat ? r.project : undefined}
        onNewProject={onNewProject}
        onSearch={() => setSearching(true)}
        onHide={toggleSide}
      />
      <PaneEdge
        of="side"
        width={sideW}
        onDrag={(w) => {
          setDragging("side");
          setSideW(clampSide(w));
        }}
        onDone={(w) => {
          setDragging(undefined);
          setSideW(clampSide(w));
          setSideWidth(w);
        }}
      />
      <main className="mmain" data-testid="main">
        <button
          type="button"
          className="gbtn plain show-side"
          aria-label="Show Sidebar"
          title="Show Sidebar (⌃⌘S)"
          onClick={toggleSide}
          data-testid="show-sidebar"
        >
          <Icon name="sidebar" size="s" />
        </button>
        {conn === "offline" && (
          <p className="offline-line" data-testid="offline">
            Reconnecting…
          </p>
        )}
        <PlaceContext.Provider value="main">{main}</PlaceContext.Provider>
      </main>
      {pane && (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
        <aside className="mpane" data-testid="pane" inert={!r.pane} onKeyDown={paneArrowKeys}>
          <PlaceContext.Provider value="pane">{pane}</PlaceContext.Provider>
        </aside>
      )}
      {r.pane && (
        <PaneEdge
          width={fit(paneW)}
          onDrag={(w) => {
            setDragging("pane");
            setPaneW(fit(w));
          }}
          onDone={(w) => {
            setDragging(undefined);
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
