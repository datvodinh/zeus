import { cx, Icon } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useRef, useState } from "react";
import { useKeysClear } from "../../features/connections/index.ts";
import { GettingStarted } from "../../features/getting-started/index.ts";
import { useInboxClear } from "../../features/inbox/index.ts";
import { PlaceContext } from "../../hooks/page/usePlace.ts";
import { useWay } from "../../hooks/page/useWay.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { isSettingsPath, navigate, pageUnderSettings } from "../../lib/router.ts";
import { paneArrowKeys } from "../../lib/window/arrowKeys.ts";
import { useFirst } from "../../lib/window/inspector.ts";
import { Goals, goalOf, WIDEST } from "./edges/goals.ts";
import { PaneEdge } from "./edges/PaneEdge.tsx";
import { useWindowWidth } from "./edges/windowWidth.ts";
import { FirstRun } from "./FirstRun.tsx";
import { useDeskKeys } from "./keys.ts";
import { MacSidebar } from "./MacSidebar.tsx";
import { MacStrip } from "./MacStrip.tsx";
import { Palette } from "./Palette.tsx";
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
  TIGHT,
} from "./pane.ts";
import { usePaneMove } from "./paneMove.ts";
import { type MacPlace, useMacRoute } from "./routes.tsx";
import { Swap } from "./Swap.tsx";
import {
  clampSide,
  isOpen,
  placeOf,
  type Spot,
  STRIP,
  setSideHidden,
  setSideWidth,
  sideHidden,
  sideOf,
  sideWidth,
} from "./side.ts";
import { useWindowTitle } from "./title.ts";

const before = (list: number, side?: string) => STRIP + (side ? 0 : list);

export function MacShell({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const [searching, setSearching] = useState(false);
  const [slid, setSlid] = useState(false);
  const [paneW, setPaneW] = useState(() => ({ base: paneWidth(), wide: paneWidth(true) }));
  const [sideW, setSideW] = useState(sideWidth);
  const [hidden, setHidden] = useState(sideHidden);
  const root = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLElement>(null);
  const aside = useRef<HTMLElement>(null);
  const [goals] = useState(() => new Goals());
  const fallback = projects.find((p) => p.id === lastProject())?.id ?? projects[0]?.id;
  const start = <GettingStarted onNewProject={onNewProject} />;
  const r = useMacRoute(path, fallback);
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
  const at = (isSettingsPath(path) && pageUnderSettings()) || path;
  const spot = placeOf(at);
  const folds = spot === "/";
  const { moving, from = at } = usePaneMove(at, spot, !!r.pane);
  const turns = moving === "turn";
  const left = useMacRoute(from, fallback);
  const pane = r.pane ?? (moving === "out" || turns ? left.pane : undefined);
  const paneSpot = r.pane ? spot : placeOf(from);
  const beside = useBeside(r);
  const wasBeside = useBeside(left);
  const wide = r.pane ? !!r.wide : !!left.wide;
  const winW = useWindowWidth((win, done) => lay(sideW, wide ? paneW.wide : paneW.base, done, win));
  const narrow = winW < TIGHT;
  const clear = useInboxClear();
  const keyless = useKeysClear();
  const gives = (place: MacPlace) => (narrow && !!place.pane) || !!place.focus;
  const sideAt = (spot: Spot, place: MacPlace) =>
    sideOf(spot, { hidden, gives: gives(place), slid, clear, keyless });
  const side = sideAt(spot, r);
  const wasSide = sideAt(placeOf(from), left);
  /** The list goes away with what is in it. */
  const lists =
    turns && !isOpen(side) && isOpen(wasSide) ? { path: from, place: left } : { path: at, place: r };
  const alone = !!side && side !== "over";
  const listed = (w: number, win = winW) => clampSide(w, win, !!r.pane && !narrow);
  const listW = listed(sideW);
  /** A pane that leaves keeps its width, though the list is back by then. */
  const fit = (w: number, list = listW, win = winW) =>
    clampPane(w, win, before(list, r.pane ? side : wasSide));
  const roomOf = (w: number, list = listW, win = winW) => win - before(list, side) - (r.pane ? w : 0);
  const width = fit(wide ? paneW.wide : paneW.base);
  /** In the order of the list, from the top. */
  const way = useWay(at === "/archived" ? projects.length : projects.findIndex((p) => p.id === r.project));
  const toggleSide = () => {
    if (!folds) return;
    if (gives(r)) return setSlid((s) => !s);
    setSideHidden(!hidden);
    setHidden(!hidden);
  };
  /** The button you press goes with the list, and the keyboard goes on from the one that undoes it. */
  const fold = () => {
    toggleSide();
    requestAnimationFrame(() => root.current?.querySelector<HTMLElement>(".opens, .hides")?.focus());
  };
  useDeskKeys({
    projects: projects.map((p) => p.id),
    project: r.chat ? r.project : undefined,
    onSearch: () => setSearching((s) => !s),
    onSidebar: toggleSide,
  });
  const main: ReactNode =
    r.main ?? (projects.length === 0 ? <FirstRun onNewProject={onNewProject} start={start} /> : null);
  /** A step of an edge, the window's own too, only moves the columns. A render of the window would go through both of its
   *  pages each time. */
  function lay(sideTo: number, paneTo: number, done: boolean, win = winW) {
    const list = listed(sideTo, win);
    const to = fit(paneTo, list, win);
    for (const el of root.current ? [root.current, ...root.current.children] : []) {
      if (!(el instanceof HTMLElement)) continue;
      el.style.setProperty("--side-w", `${list}px`);
      el.style.setProperty("--pane-w", `${to}px`);
    }
    goals.goes(
      [
        [stage.current, Math.min(roomOf(to, list, win), WIDEST)],
        [aside.current, to],
      ],
      done,
    );
  }
  const drags = (edge?: "pane" | "side") => {
    if (edge) root.current?.setAttribute("data-resizing", edge);
    else root.current?.removeAttribute("data-resizing");
  };
  const resize = (w: number, done: boolean) => {
    drags(done ? undefined : "pane");
    lay(listW, w, done);
    if (!done) return;
    setPaneW((was) => ({ ...was, [wide ? "wide" : "base"]: fit(w) }));
    setPaneWidth(fit(w), wide);
  };
  const resizeSide = (w: number, done: boolean) => {
    drags(done ? undefined : "side");
    lay(w, wide ? paneW.wide : paneW.base, done);
    if (!done) return;
    setSideW(listed(w));
    setSideWidth(listed(w));
  };
  const room = roomOf(width);
  const lines = goalOf(Math.min(room, WIDEST));
  /** Each column has them as its own (`frame.css`). */
  const widths = { "--side-w": `${listW}px`, "--pane-w": `${width}px` };
  const tools = beside && !r.pane ? "calc(var(--tool) + 8px)" : "0px";
  const all = { "--way": way, "--tools": tools };
  const edge = before(listW, side);
  const stands = {
    stage: { ...all, ...lines, left: `calc(${edge}px - var(--left))`, width: room },
    pane: { ...all, ...goalOf(width), right: 0, width },
  };
  return (
    <div
      ref={root}
      className="window"
      data-pane={r.pane ? "open" : undefined}
      data-moving={moving}
      data-side={side}
      data-float={folds ? undefined : ""}
      data-tools={beside ? "" : undefined}
      style={{ ...widths, "--way": way } as CSSProperties}
      data-testid="mac-window"
    >
      <MacStrip path={at} project={fallback} alone={alone} onShow={folds && alone ? fold : undefined} />
      <MacSidebar
        width={listW}
        path={lists.path}
        project={lists.place.chat ? lists.place.project : undefined}
        slides={turns && isOpen(side) !== isOpen(wasSide)}
        onNewProject={onNewProject}
        onHide={fold}
      />
      <PaneEdge
        of="side"
        width={listW}
        onDrag={(w) => resizeSide(w, false)}
        onDone={(w) => resizeSide(w, true)}
      />
      {side === "over" && <div className="outside" aria-hidden="true" onPointerDown={() => setSlid(false)} />}
      <main
        ref={stage}
        className="stage"
        style={{ ...lines, ...widths, "--left": `${edge}px` } as CSSProperties}
        data-testid="main"
      >
        <PlaceContext.Provider value="main">
          <Swap stands={stands.stage} holds={turns} back={turns && spot !== "/inbox"}>
            {main}
          </Swap>
        </PlaceContext.Provider>
      </main>
      {pane && (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
        <aside
          ref={aside}
          className={cx("pane slim", paneSpot !== "/" && "panel rim")}
          style={{ ...goalOf(width), ...widths }}
          data-testid="pane"
          inert={!r.pane}
          onKeyDown={paneArrowKeys}
        >
          <PlaceContext.Provider value="pane">
            <Swap stands={stands.pane} holds={turns} back={turns}>
              {pane}
            </Swap>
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
      {beside ? (
        <Inspector place={r} to={beside} />
      ) : (
        turns && wasBeside && <Inspector place={left} to={wasBeside} goes />
      )}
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

/** Where the button beside a page leads: what its pane shows, or the page alone. */
function useBeside({ pane, home }: MacPlace): string | undefined {
  const first = useFirst(home);
  return pane ? home : home && paneOf(home, first);
}

function Inspector({ place, to, goes }: { place: MacPlace; to: string; goes?: boolean }) {
  const open = !!place.pane;
  const label = `${open ? "Hide" : "Show"} ${place.chat ? "Threads" : "Details"}`;
  return (
    <button
      type="button"
      className={cx("ib press itog glass", goes && "goes")}
      inert={goes}
      aria-label={label}
      aria-pressed={open}
      title={label}
      onClick={() => navigate(to)}
      data-testid={goes ? undefined : "open-threads"}
    >
      <Icon name="panel" size={15} weight={2.2} />
    </button>
  );
}
