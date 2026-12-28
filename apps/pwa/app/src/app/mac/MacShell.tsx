import { Badge, cx, Icon, IconButton } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useRef, useState } from "react";
import { GettingStarted } from "../../features/getting-started/index.ts";
import { useInboxCount } from "../../features/inbox/index.ts";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWay } from "../../hooks/page/useWay.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { paneArrowKeys } from "../../lib/window/arrowKeys.ts";
import { useFirst } from "../../lib/window/inspector.ts";
import { rootZoom } from "../../lib/window/textSize.ts";
import { FirstRun } from "./FirstRun.tsx";
import { Goals, goalOf } from "./goals.ts";
import { useDeskKeys } from "./keys.ts";
import { MacSidebar } from "./MacSidebar.tsx";
import { Palette } from "./Palette.tsx";
import { PaneEdge } from "./PaneEdge.tsx";
import {
  clampPane,
  kindOf,
  lastProject,
  PANE,
  paneOf,
  paneWidth,
  setLastPane,
  setLastProject,
  setPaneOpen,
  setPaneWidth,
} from "./pane.ts";
import { usePaneMove } from "./paneMove.ts";
import { type MacPlace, useMacRoute } from "./routes.tsx";
import { Swap } from "./Swap.tsx";
import { clampSide, setSideHidden, setSideWidth, sideHidden, sideWidth } from "./side.ts";
import { useWindowTitle } from "./title.ts";

function useWindowWidth(): number {
  const [w, setW] = useState(() => window.innerWidth);
  useEffect(() => {
    const resized = () => setW(window.innerWidth);
    window.addEventListener("resize", resized);
    return () => window.removeEventListener("resize", resized);
  }, []);
  return w / rootZoom();
}

const places = ["/inbox", "/schedules", "/machines"];

export function MacShell({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const [searching, setSearching] = useState(false);
  const [slid, setSlid] = useState(false);
  const [paneW, setPaneW] = useState(() => ({ base: paneWidth(), wide: paneWidth(true) }));
  const [sideW, setSideW] = useState(sideWidth);
  const [hidden, setHidden] = useState(sideHidden);
  const [dragging, setDragging] = useState<"pane" | "side">();
  const root = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLElement>(null);
  const aside = useRef<HTMLElement>(null);
  const [goals] = useState(() => new Goals());
  const winW = useWindowWidth();
  const count = useInboxCount();
  const fallback = projects.find((p) => p.id === lastProject())?.id ?? projects[0]?.id;
  const start = <GettingStarted onNewProject={onNewProject} />;
  const r = useMacRoute(path, fallback);
  const first = useFirst(r.home);
  const beside = r.pane ? r.home : r.home && paneOf(r.home, first);
  useWindowTitle(r.chat ? projects.find((p) => p.id === r.project)?.name : undefined);
  useEffect(() => {
    if (r.project) setLastProject(r.project);
  }, [r.project]);
  useEffect(() => {
    if (!r.home || r.over) return;
    setPaneOpen(!!r.pane, kindOf(r.home));
    if (r.pane) setLastPane(r.home, path);
  }, [r.home, r.pane, r.over, path]);
  useEffect(() => {
    if (path === "/search") setSearching(true);
  }, [path]);
  useEffect(() => setSlid(false), [path]);
  const { moving, from } = usePaneMove(path, !!r.pane);
  const left = useMacRoute(from ?? path, fallback);
  const pane = r.pane ?? (moving === "out" ? left.pane : undefined);
  const wide = r.pane ? !!r.wide : !!left.wide;
  const tucked = (winW < 1000 && !!r.pane) || !!r.focus;
  const taken = (side: number) => (tucked || hidden ? 0 : side);
  const fit = (w: number, side = sideW) => clampPane(w, winW, taken(side));
  const roomOf = (pane: number, side = sideW) => winW - taken(side) - (r.pane ? pane : 0);
  const width = fit(wide ? paneW.wide : paneW.base);
  const place = places.findIndex((x) => path.startsWith(x));
  const way = useWay(place >= 0 ? place : places.length + projects.findIndex((p) => p.id === r.project));
  const toggleSide = () => {
    if (tucked) return setSlid((s) => !s);
    setSideHidden(!hidden);
    setHidden(!hidden);
  };
  useDeskKeys({
    projects: projects.map((p) => p.id),
    project: r.chat ? r.project : undefined,
    onSearch: () => setSearching((s) => !s),
    onSidebar: toggleSide,
  });
  const side = tucked ? (slid ? "over" : "tucked") : hidden ? "hidden" : undefined;
  const main: ReactNode =
    r.main ?? (projects.length === 0 ? <FirstRun onNewProject={onNewProject} start={start} /> : null);
  /** A step of an edge only moves the columns. A render of the window would go through both of its pages each time. */
  const lay = (sideTo: number, paneTo: number, done: boolean) => {
    const style = root.current?.style;
    const to = fit(paneTo, sideTo);
    style?.setProperty("--side-w", `${sideTo}px`);
    style?.setProperty("--pane-w", `${to}px`);
    goals.goes(
      [
        [stage.current, roomOf(to, sideTo)],
        [aside.current, to - PANE.rim],
      ],
      done,
    );
  };
  const resize = (w: number, done: boolean) => {
    setDragging(done ? undefined : "pane");
    lay(sideW, w, done);
    if (!done) return;
    setPaneW((was) => ({ ...was, [wide ? "wide" : "base"]: fit(w) }));
    setPaneWidth(fit(w), wide);
  };
  const resizeSide = (w: number, done: boolean) => {
    setDragging(done ? undefined : "side");
    lay(clampSide(w), wide ? paneW.wide : paneW.base, done);
    if (!done) return;
    setSideW(clampSide(w));
    setSideWidth(w);
  };
  return (
    <div
      ref={root}
      className="window"
      data-pane={r.pane ? "open" : undefined}
      data-moving={moving}
      data-side={side}
      data-tools={beside ? "" : undefined}
      data-resizing={dragging}
      style={{ "--pane-w": `${width}px`, "--side-w": `${sideW}px`, "--way": way } as CSSProperties}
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
        onDrag={(w) => resizeSide(w, false)}
        onDone={(w) => resizeSide(w, true)}
      />
      {slid && tucked && <div className="outside" aria-hidden="true" onPointerDown={() => setSlid(false)} />}
      <main ref={stage} className="stage" style={goalOf(roomOf(width))} data-testid="main">
        <PlaceContext.Provider value="main">
          <Swap>{main}</Swap>
        </PlaceContext.Provider>
        {side && (
          <IconButton
            icon="sidebar"
            label="Show Sidebar"
            size={18}
            weight={2}
            glass
            onClick={toggleSide}
            testId="show-sidebar"
            className="openside"
          >
            <Badge count={count} />
          </IconButton>
        )}
      </main>
      {pane && (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
        <aside
          ref={aside}
          className="pane panel slim rim"
          style={goalOf(width - PANE.rim)}
          data-testid="pane"
          inert={!r.pane}
          onKeyDown={paneArrowKeys}
        >
          <PlaceContext.Provider value="pane">
            <Swap>{pane}</Swap>
          </PlaceContext.Provider>
        </aside>
      )}
      {r.pane && (
        <PaneEdge
          width={width}
          base={wide ? PANE.wide : PANE.base}
          onDrag={(w) => resize(w, false)}
          onDone={(w) => resize(w, true)}
        />
      )}
      {beside && <Inspector place={r} to={beside} />}
      {r.over && <PlaceContext.Provider value="main">{r.over}</PlaceContext.Provider>}
      {searching && (
        <Palette
          project={r.project}
          onClose={() => {
            setSearching(false);
            if (path === "/search") navigate(r.project ? `/p/${r.project}` : "/", true);
          }}
        />
      )}
    </div>
  );
}

function Inspector({ place, to }: { place: MacPlace; to: string }) {
  const open = !!place.pane;
  const label = `${open ? "Hide" : "Show"} ${place.chat ? "Threads" : "Details"}`;
  return (
    <button
      type="button"
      className={cx("ib itog", open && "on")}
      aria-label={label}
      aria-pressed={open}
      title={label}
      onClick={() => navigate(to)}
      data-testid="open-threads"
    >
      <Icon name="panel" size={18} />
    </button>
  );
}
