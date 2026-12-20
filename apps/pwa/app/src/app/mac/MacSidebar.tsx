import { signOut } from "@app/client";
import type { Project } from "@app/protocol";
import { Icon, type IconName } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { projectMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { MochiAvatar } from "../../components/mochi/Avatar.tsx";
import { GettingStarted } from "../../features/getting-started/index.ts";
import { useInboxCount } from "../../features/inbox/index.ts";
import { useAuth } from "../../hooks/useAuth.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { arrowKeys } from "../../lib/arrowKeys.ts";
import { navigate } from "../../lib/router.ts";
import { paneOpen } from "./pane.ts";

function SideRow({
  icon,
  label,
  on,
  count = 0,
  to,
  testId,
}: {
  icon: IconName;
  label: string;
  on: boolean;
  count?: number;
  to: string;
  testId: string;
}) {
  return (
    <a
      href={to}
      className={on ? "srow on" : "srow"}
      aria-current={on ? "page" : undefined}
      onClick={(e) => {
        e.preventDefault();
        navigate(to);
      }}
      data-testid={testId}
    >
      <span className="smark">
        <Icon name={icon} />
      </span>
      <span className="lb">{label}</span>
      {count > 0 && (
        <span className="badge" data-testid="inbox-badge">
          {count}
        </span>
      )}
    </a>
  );
}

/** "15:18" today, "Mon" within a week, "Nov 12" before (as the iPhone's rows write it). */
function when(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  const now = new Date();
  if (d.toDateString() === now.toDateString())
    return d.toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    });
  if (now.getTime() - ms < 6 * 86_400_000) return d.toLocaleDateString([], { weekday: "short" });
  return d.toLocaleDateString([], { month: "short", day: "numeric" });
}

/** The last message: yours start with "You:", a thread's with its title, a thread that asks with "<title> asks:". */
function Preview({ p }: { p: Project }) {
  const m = p.lastMessage;
  const asks = p.openQuestions > 0;
  if (!m) return <span className="pv">{p.repository || p.repos.join(", ")}</span>;
  const lead =
    m.from === "user"
      ? "You: "
      : m.from === "thread" && m.threadTitle
        ? `${m.threadTitle}${asks ? " asks" : ""}: `
        : "";
  return (
    <span className={asks ? "pv asks" : "pv"}>
      {lead && <b>{lead}</b>}
      {m.text}
    </span>
  );
}

/** A project in the sidebar (design system 03, The sidebar): 44 tall on two lines, a 28 Mochi, its name over the
 * last message on one line. */
function ProjectRow({ p, on }: { p: Project; on: boolean }) {
  const n = p.openQuestions > 0 ? p.openQuestions : p.unread;
  const to = `/p/${p.id}${paneOpen() ? "/threads" : ""}`;
  const c = useClient();
  const { reload } = useProjects();
  const hold = useHold(() => projectMenu(c, p, reload));
  return (
    <a
      {...hold}
      href={to}
      className={on ? "prow on" : "prow"}
      aria-current={on ? "page" : undefined}
      onClick={(e) => {
        e.preventDefault();
        navigate(to);
      }}
      data-testid="project-row"
    >
      <span className="pav">
        <MochiAvatar id={p.id} avatar={p.avatar} size={28} />
        {p.activeThreads > 0 && (
          <span className="wdot" data-testid="working-dot">
            <i />
            <i />
            <i />
          </span>
        )}
      </span>
      <span className="pbody">
        <span className="ptop">
          <b className="pname">{p.name}</b>
          <span className="ptime">{when(Number(p.lastMessage?.atMs ?? p.createdMs))}</span>
        </span>
        <span className="pbot">
          <Preview p={p} />
          <span className="pcount">
            {n > 0 && (
              <span
                className={p.openQuestions > 0 ? "badge" : "badge raised"}
                data-testid={p.openQuestions > 0 ? "question-count" : "unread-count"}
              >
                {n}
              </span>
            )}
          </span>
        </span>
      </span>
    </a>
  );
}

/** The account at the bottom of the sidebar: the initial, the name, and a menu with Settings and Sign Out. */
function Account() {
  const { auth } = useAuth();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const close = (e: MouseEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    window.addEventListener("mousedown", close);
    return () => window.removeEventListener("mousedown", close);
  }, [open]);
  const name = auth.name || auth.email || "";
  return (
    <div className="sacct" ref={ref}>
      {open && (
        <div className="mmenu" role="menu" data-testid="account-menu-list">
          <div
            role="menuitem"
            tabIndex={-1}
            onClick={() => {
              setOpen(false);
              navigate("/settings");
            }}
            data-testid="side-settings"
          >
            Settings…
          </div>
          <div
            role="menuitem"
            tabIndex={-1}
            onClick={() => {
              setOpen(false);
              void signOut().then(() => location.assign("/"));
            }}
            data-testid="side-sign-out"
          >
            Sign Out
          </div>
        </div>
      )}
      <button
        type="button"
        className="srow"
        onClick={() => setOpen(!open)}
        aria-haspopup="menu"
        aria-expanded={open}
        data-testid="side-account"
      >
        <span className="smark acct">{name.trim().slice(0, 1).toUpperCase()}</span>
        <span className="lb">{name}</span>
        <Icon name="updown" size="xs" className="l3" />
      </button>
    </div>
  );
}

/** The Mac's sidebar (design system 03, The sidebar): Hide Sidebar and New Project, Getting started while it lasts,
 * the search field, Inbox, Schedules and Machines, the projects, and the account pinned to the bottom. The arrow
 * keys move from row to row. */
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
  const count = useInboxCount();
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- the arrow keys move between its rows
    <nav className="mside" aria-label="Sidebar" onKeyDown={arrowKeys} data-testid="sidebar">
      <div className="stop">
        <button
          type="button"
          className="gbtn plain"
          aria-label="Hide Sidebar"
          title="Hide Sidebar (⌃⌘S)"
          onClick={onHide}
          data-testid="hide-sidebar"
        >
          <Icon name="sidebar" size="s" />
        </button>
        <button
          type="button"
          className="gbtn plain new-project"
          aria-label="New Project"
          title="New Project"
          onClick={onNewProject}
          data-testid="new-project"
        >
          <Icon name="plus" size="s" />
        </button>
      </div>
      <GettingStarted onNewProject={onNewProject} />
      <button
        type="button"
        className="ssearch"
        title="Search (⌘K)"
        onClick={onSearch}
        data-testid="side-search"
      >
        <Icon name="search" size="s" />
        <span className="lb">Search</span>
        <kbd>⌘K</kbd>
      </button>
      <div className="srows">
        <SideRow
          icon="inbox"
          label="Inbox"
          on={path.startsWith("/inbox")}
          count={count}
          to="/inbox"
          testId="side-inbox"
        />
        <SideRow
          icon="calendar"
          label="Schedules"
          on={path === "/schedules" || path.startsWith("/schedules/")}
          to="/schedules"
          testId="side-schedules"
        />
        <SideRow
          icon="monitor"
          label="Machines"
          on={path.startsWith("/machines")}
          to="/machines"
          testId="side-machines"
        />
      </div>
      {projects.length > 0 && <div className="sgroup">Projects</div>}
      <div className="sprojects" data-testid="side-projects">
        {projects.map((p) => (
          <ProjectRow key={p.id} p={p} on={p.id === project} />
        ))}
        {archived.length > 0 && (
          <SideRow
            icon="archive"
            label="Archived"
            on={path === "/archived"}
            count={archived.length}
            to="/archived"
            testId="side-archived"
          />
        )}
      </div>
      <Account />
    </nav>
  );
}
