import type { Project } from "@app/protocol";
import { cx, Icon, IconButton, lookOf } from "@app/ui";
import type { CSSProperties, MouseEvent } from "react";
import { Face } from "../../components/glass/index.ts";
import { SideList } from "../../components/list/SideList.tsx";
import { projectMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { AgentsColumn } from "../../features/agents/index.ts";
import { ConnectionsColumn } from "../../features/connections/index.ts";
import { InboxColumn } from "../../features/inbox/index.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { when } from "../../lib/format.ts";
import { asks, lastAt, lastWords, moodOf } from "../../lib/project.ts";
import { match, navigate } from "../../lib/router.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { addressOf } from "./pane.ts";
import { Swap } from "./Swap.tsx";
import { placeOf, sideTip } from "./side.ts";

const goes = (home: string) => (e: MouseEvent) => {
  e.preventDefault();
  navigate(addressOf(home));
};

const state = { ask: ", needs you", work: ", working" };

function says(p: Project): string {
  const mood = moodOf(p);
  const name = `${p.name}${mood ? state[mood] : ""}${p.muted ? ", muted" : ""}`;
  return [name, lastWords(p)].filter(Boolean).join(". ");
}

function ProjectRow({ p, on }: { p: Project; on: boolean }) {
  const c = useClient();
  const { reload } = useProjects();
  const hold = useHold(() => projectMenu(c, p, reload));
  const home = `/p/${p.id}`;
  const mood = moodOf(p);
  return (
    <a
      {...hold}
      href={addressOf(home)}
      className={cx("prow", on && "on", p.muted && "muted")}
      aria-current={on ? "page" : undefined}
      aria-label={says(p)}
      onClick={goes(home)}
      data-testid="project-row"
    >
      <Face look={lookOf(p.id, p.avatar)} mood={mood} />
      <span className="words2">
        <span className="top">
          <b className="t-strong one">{p.name}</b>
          <span className="t-sub t3 num">{p.muted ? "Muted" : when(lastAt(p))}</span>
        </span>
        <span className={cx("t-sub one", asks(p) || p.unread > 0 ? "t1" : "t2")}>{lastWords(p)}</span>
      </span>
    </a>
  );
}

function Archived({ count, on }: { count: number; on: boolean }) {
  return (
    <a
      href="/archived"
      className={cx("srow", on && "on")}
      aria-current={on ? "page" : undefined}
      onClick={goes("/archived")}
      data-testid="side-archived"
    >
      <span className="gl">
        <Icon name="archive" size={20} />
      </span>
      <span className="grow one">Archived</span>
      <span className="t-sub t3 num">{count}</span>
    </a>
  );
}

/** The list beside the strip of icons: your projects, what waits for you, the agents or the keys. */
export function MacSidebar({
  width,
  path,
  project,
  slides,
  onNewProject,
  onHide,
}: {
  width: number;
  path: string;
  project?: string;
  /** The list comes or goes with its column, so it takes no other's place. */
  slides?: boolean;
  onNewProject: () => void;
  onHide: () => void;
}) {
  const { projects, archived = [] } = useProjects();
  const at = placeOf(path);
  return (
    <div
      className={cx("side", slides && "slides")}
      style={{ "--side-w": `${width}px` } as CSSProperties}
      data-testid="sidebar"
    >
      <SideList
        title="Projects"
        away={at !== "/"}
        onKeyDown={arrowKeys}
        testId="side-projects"
        right={
          <>
            <IconButton
              icon="plus"
              label="New Project"
              size={18}
              weight={2}
              onClick={onNewProject}
              testId="new-project"
            />
            <button
              type="button"
              className="ib press hides"
              aria-label="Hide Sidebar"
              title={sideTip("Hide")}
              onClick={onHide}
              data-testid="hide-sidebar"
            >
              <Icon name="sidebar" size={17} weight={2} />
            </button>
          </>
        }
        foot={archived.length > 0 && <Archived count={archived.length} on={path === "/archived"} />}
      >
        {projects.map((p) => (
          <ProjectRow key={p.id} p={p} on={p.id === project} />
        ))}
      </SideList>
      <Swap back>
        {at === "/inbox" ? (
          <InboxColumn id={match("/inbox/:id", path)?.id} />
        ) : at === "/machines/agents" ? (
          <AgentsColumn id={match("/machines/agents/:id", path)?.id} />
        ) : at === "/machines/connections" ? (
          <ConnectionsColumn name={match("/machines/connections/:name", path)?.name} />
        ) : null}
      </Swap>
    </div>
  );
}
