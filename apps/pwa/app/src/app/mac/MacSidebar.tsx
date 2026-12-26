import type { Project } from "@app/protocol";
import { Badge, cx, Icon, IconButton, type IconName, lookOf } from "@app/ui";
import type { ReactNode } from "react";
import { Face } from "../../components/glass/index.ts";
import { projectMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { useInboxCount } from "../../features/inbox/index.ts";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { moodOf } from "../../lib/project.ts";
import { navigate } from "../../lib/router.ts";
import { isApple } from "../../lib/window/appearance.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { addressOf } from "./pane.ts";

function SideRow({
  icon,
  label,
  on,
  home,
  testId,
  children,
}: {
  icon: IconName;
  label: string;
  on: boolean;
  home: string;
  testId: string;
  children?: ReactNode;
}) {
  return (
    <a
      href={addressOf(home)}
      className={cx("srow", on && "on")}
      aria-current={on ? "page" : undefined}
      onClick={(e) => {
        e.preventDefault();
        navigate(addressOf(home));
      }}
      data-testid={testId}
    >
      <span className="gl">
        <Icon name={icon} size={20} />
      </span>
      <span className="grow one">{label}</span>
      {children}
    </a>
  );
}

const state = { ask: ", needs you", work: ", at work" };

function says(p: Project): string {
  const mood = moodOf(p);
  return `${p.name}${mood ? state[mood] : ""}${p.muted ? ", muted" : ""}`;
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
      className={cx("prow", on && "on", mood === "ask" && "asks", p.muted && "muted")}
      aria-current={on ? "page" : undefined}
      aria-label={says(p)}
      onClick={(e) => {
        e.preventDefault();
        navigate(addressOf(home));
      }}
      data-testid="project-row"
    >
      <Face look={lookOf(p.id, p.avatar)} mood={mood} />
      <span className="pn one">{p.name}</span>
    </a>
  );
}

export function MacSidebar({
  path,
  project,
  onNewProject,
  onSearch,
  onHide,
}: {
  path: string;
  project?: string;
  onNewProject: () => void;
  onSearch: () => void;
  onHide: () => void;
}) {
  const { projects, archived = [] } = useProjects();
  const { auth } = useAuth();
  const count = useInboxCount();
  const mac = isApple();
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
    <nav className="side panel rim" aria-label="Sidebar" onKeyDown={arrowKeys} data-testid="sidebar">
      <div className="side-top">
        <IconButton
          icon="sidebar"
          label="Hide Sidebar"
          hint={`Hide Sidebar (${mac ? "⌃⌘S" : "Ctrl Alt S"})`}
          size={18}
          weight={2}
          onClick={onHide}
          testId="hide-sidebar"
        />
      </div>
      <button type="button" className="srow find" onClick={onSearch} data-testid="side-search">
        <span className="gl">
          <Icon name="search" size={17} />
        </span>
        <span className="grow">Search</span>
        <span className="k">{mac ? "⌘K" : "Ctrl K"}</span>
      </button>
      <SideRow icon="inbox" label="Inbox" on={path.startsWith("/inbox")} home="/inbox" testId="side-inbox">
        <Badge count={count} testId="inbox-badge" />
      </SideRow>
      <SideRow
        icon="calendar"
        label="Agenda"
        on={path === "/schedules" || path.startsWith("/schedules/")}
        home="/schedules"
        testId="side-schedules"
      />
      <SideRow
        icon="monitor"
        label="Machines"
        on={path.startsWith("/machines")}
        home="/machines"
        testId="side-machines"
      />
      <div className="slabel">
        <span>Projects</span>
        <IconButton
          icon="plus"
          label="New Project"
          size={15}
          weight={2}
          onClick={onNewProject}
          testId="new-project"
        />
      </div>
      <div className="plist" data-testid="side-projects">
        {projects.map((p) => (
          <ProjectRow key={p.id} p={p} on={p.id === project} />
        ))}
        {archived.length > 0 && (
          <SideRow
            icon="archive"
            label="Archived"
            on={path === "/archived"}
            home="/archived"
            testId="side-archived"
          >
            <span className="t-small t3 num">{archived.length}</span>
          </SideRow>
        )}
      </div>
      <button
        type="button"
        className="srow self"
        title="Settings"
        onClick={() => navigate("/settings")}
        data-testid="side-account"
      >
        <Face />
        <span className="grow one">{auth.name || auth.email || "You"}</span>
      </button>
    </nav>
  );
}
