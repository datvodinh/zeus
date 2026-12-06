import { Icon, type IconName, projectIcons, projectLook } from "@app/ui";
import type { ReactNode } from "react";
import { useAuth } from "../hooks/useAuth.ts";
import { useClient, useLoad, useView } from "../hooks/useClient.ts";
import { useProjects } from "../hooks/useProjects.ts";
import { initials } from "../lib/format.ts";
import { match, navigate } from "../lib/router.ts";

/** The project a thread's page belongs to, so the sidebar keeps that project open. */
function useThreadProject(path: string): string | undefined {
  const c = useClient();
  const m = match("/t/:thread", path) ?? match("/t/:thread/takeover", path);
  if (!m) return undefined;
  return c.core.thread(m.thread as string).thread?.project;
}

function go(to: string) {
  return (e: React.MouseEvent) => {
    e.preventDefault();
    navigate(to);
  };
}

/**
 * The wide sidebar: Search and Inbox, then three sections. Projects (each opens to Chat, Artifacts and Schedules),
 * Workers and Connections. The fullest usage meter and the account sit at the bottom.
 */
export function Sidebar({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const { auth } = useAuth();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [path]);
  const threadProject = useThreadProject(path);
  const active = projects.find((p) => path.startsWith(`/p/${p.id}`))?.id ?? threadProject ?? projects[0]?.id;
  const badge =
    inbox.pending.length + inbox.logins.length + inbox.questions.filter((q) => q.from !== "policy").length;
  const workers = fleet.machines.filter((m) => m.status === "approved");
  const top = fleet.usage.toSorted((a, b) => b.utilization - a.utilization)[0];
  const link = (to: string, icon: IconName, label: string, on: boolean, extra?: ReactNode, cls = "") => (
    <a href={to} className={`${on ? "on" : ""} ${cls}`} onClick={go(to)}>
      <Icon name={icon} size="s" />
      <span className="lb">{label}</span>
      {extra}
    </a>
  );
  return (
    <nav className="side glass-side" aria-label="Sidebar" data-testid="sidebar">
      <a href="/search" className="side-search" onClick={go("/search")} data-testid="side-search">
        <Icon name="search" size="s" />
        <span className="lb">Search</span>
      </a>
      {link(
        "/inbox",
        "inbox",
        "Inbox",
        path.startsWith("/inbox"),
        badge > 0 ? (
          <span className="badge" data-testid="inbox-badge">
            {badge}
          </span>
        ) : undefined,
      )}

      <div className="h">
        Projects
        <button type="button" aria-label="New Project" onClick={onNewProject} data-testid="new-project">
          <Icon name="plus" size="xs" />
        </button>
      </div>
      {projects.map((p) => {
        const open = p.id === active;
        const Mark = projectIcons[projectLook(p.id, p.icon, p.color).icon];
        const at = (sub: string) => path === `/p/${p.id}${sub}` || path.startsWith(`/p/${p.id}${sub}/`);
        return (
          <div key={p.id} className="col" style={{ gap: 2 }}>
            <a href={`/p/${p.id}`} className="proj" onClick={go(`/p/${p.id}`)}>
              {Mark && <Mark className="i" size={17} strokeWidth={1.6} aria-hidden />}
              <span className="lb">{p.name}</span>
              {p.openThreads > 0 && <span className="n">{p.openThreads}</span>}
              <Icon name={open ? "chevD" : "chevR"} size="xs" />
            </a>
            {open && (
              <>
                {link(
                  `/p/${p.id}`,
                  "chat",
                  "Chat",
                  path === `/p/${p.id}` || threadProject === p.id || at("/coordinator") || at("/threads"),
                  undefined,
                  "sub",
                )}
                {link(`/p/${p.id}/artifacts`, "doc", "Artifacts", at("/artifacts"), undefined, "sub")}
                {link(`/p/${p.id}/schedules`, "clock", "Schedules", at("/schedules"), undefined, "sub")}
              </>
            )}
          </div>
        );
      })}

      <div className="h">
        Workers
        <a
          href="/workers/new"
          aria-label="Add Worker"
          onClick={go("/workers/new")}
          data-testid="side-add-worker"
        >
          <Icon name="plus" size="xs" />
        </a>
      </div>
      {link(
        "/workers",
        "monitor",
        "Workers",
        path.startsWith("/workers"),
        <span className="n" data-testid="workers-online">
          {workers.filter((m) => m.online).length} of {workers.length} online
        </span>,
      )}

      <div className="h">Connections</div>
      {link(
        "/connections",
        "key",
        "Connections",
        path.startsWith("/connections"),
        <span className="n">{creds.data?.credentials.length ?? ""}</span>,
      )}

      <span className="sp" />
      <a
        href="/settings/usage"
        className={`side-usage ${path === "/settings/usage" ? "on" : ""}`}
        onClick={go("/settings/usage")}
        data-testid="side-usage"
      >
        <span className="row">
          <b>Usage</b>
          <span className="sp" />
          <span className="l2">{top ? `${Math.round(top.utilization * 100)}%` : "No limits yet"}</span>
        </span>
        <span className="pbar">
          <i style={{ width: `${top ? Math.min(100, top.utilization * 100) : 0}%` }} />
        </span>
      </a>
      <a
        href="/settings"
        style={{ height: 44 }}
        className={path.startsWith("/settings") && path !== "/settings/usage" ? "on" : ""}
        onClick={go("/settings/general")}
        data-testid="side-account"
      >
        <span className="side-me">{initials(auth.name)}</span>
        <span className="lb">{auth.name}</span>
      </a>
    </nav>
  );
}
