import { type AuthState, authState, Client, signOut } from "@app/client";
import type { Project } from "@app/protocol";
import { Icon, type IconName, projectColors, projectIcons, projectLook, Toast } from "@app/ui";
import { useCallback, useEffect, useRef, useState } from "react";
import { AuthContext, ProjectsContext, useAuth, useProjects } from "./ctx.tsx";
import {
  ClientContext,
  initials,
  match,
  navigate,
  useClient,
  useConnection,
  useLoad,
  usePath,
  useToast,
  useView,
  useWide,
} from "./lib.tsx";
import { AgentsScreen } from "./screens/agents.tsx";
import { ChatScreen } from "./screens/chat.tsx";
import { CredentialsScreen } from "./screens/credentials.tsx";
import { InboxScreen } from "./screens/inbox.tsx";
import { LibraryScreen } from "./screens/library.tsx";
import { MachinesScreen } from "./screens/machines.tsx";
import {
  ConnectScreen,
  NewProjectSheet,
  PairScreen,
  PasskeyStep,
  SignInScreen,
  WelcomeScreen,
} from "./screens/onboarding.tsx";
import { ProjectsScreen } from "./screens/projects.tsx";
import { SchedulesScreen } from "./screens/schedules.tsx";
import { SearchScreen } from "./screens/search.tsx";
import { SettingsScreen } from "./screens/settings.tsx";
import { TakeoverScreen, ThreadScreen } from "./screens/thread.tsx";
import { ThreadsScreen } from "./screens/threads.tsx";

// One-time values from the URL fragment: #setup=<token> (claim link), #auth=<result> (OAuth return).
function readHash(): { setup?: string; auth?: string } {
  const h = new URLSearchParams(location.hash.slice(1));
  const setup = h.get("setup") ?? undefined;
  const auth = h.get("auth") ?? undefined;
  if (setup) sessionStorage.setItem("setup", setup);
  if (setup || auth) history.replaceState(null, "", location.pathname + location.search);
  return { setup: setup ?? sessionStorage.getItem("setup") ?? undefined, auth };
}

export function App() {
  const [hash] = useState(readHash);
  const [auth, setAuth] = useState<AuthState | null>(null);
  const [error, setError] = useState(hash.auth?.startsWith("error:") ? hash.auth.slice(6) : "");
  const [client, setClient] = useState<Client | null>(null);

  const refresh = useCallback(async () => {
    try {
      setAuth(await authState());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    void refresh();
  }, [refresh]);
  // A setup or sign-in link opened in this tab: start over with it.
  useEffect(() => {
    const f = () => {
      if (/^#(setup|auth)=/.test(location.hash)) location.reload();
    };
    window.addEventListener("hashchange", f);
    return () => window.removeEventListener("hashchange", f);
  }, []);

  useEffect(() => {
    if (!auth?.signedIn) return;
    let c: Client | null = null;
    let live = true;
    void Client.open().then((x) => {
      if (!live) return x.close();
      c = x;
      setClient(x);
    });
    return () => {
      live = false;
      c?.close();
      setClient(null);
    };
  }, [auth?.signedIn]);

  return (
    <>
      <Gate auth={auth} hash={hash} error={error} refresh={refresh} client={client} />
      <ToastHost />
    </>
  );
}

function ToastHost() {
  const t = useToast();
  return t ? (
    <div className="dk">
      <Toast key={t.id} text={t.text} action={t.action} onAction={t.onAction} />
    </div>
  ) : null;
}

function Gate({
  auth,
  hash,
  error,
  refresh,
  client,
}: {
  auth: AuthState | null;
  hash: { setup?: string; auth?: string };
  error: string;
  refresh: () => Promise<void>;
  client: Client | null;
}) {
  if (!auth) return <div className="center-page dk" />;
  if (!auth.signedIn) {
    if (auth.needPasskey) return <PasskeyStep onDone={refresh} />;
    return <SignedOut auth={auth} setup={hash.setup} error={error} onSignedIn={refresh} />;
  }
  if (!client) return <div className="center-page dk" />;
  return (
    <ClientContext.Provider value={client}>
      <AuthContext.Provider value={{ auth, refresh }}>
        <Signed />
      </AuthContext.Provider>
    </ClientContext.Provider>
  );
}

function SignedOut({
  auth,
  setup,
  error,
  onSignedIn,
}: {
  auth: AuthState;
  setup?: string;
  error: string;
  onSignedIn: () => void;
}) {
  const [step, setStep] = useState<"welcome" | "signin">(auth.setup && !error ? "welcome" : "signin");
  if (step === "welcome") return <WelcomeScreen onContinue={() => setStep("signin")} />;
  return (
    <SignInScreen
      auth={auth}
      setup={setup}
      initialError={error}
      onBack={auth.setup ? () => setStep("welcome") : undefined}
      onSignedIn={onSignedIn}
    />
  );
}

// ---------- signed in ----------

function Signed() {
  const c = useClient();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const projects = useLoad((c) => c.call("projectList", {}, "projects"), []);
  // Chat activity changes project counts; refresh the list then (cheap) and every half minute.
  const reloadProjects = projects.reload;
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
    const off = c.onChange((s) => {
      if (!s.startsWith("chat:") && s !== "inbox") return;
      clearTimeout(t);
      t = setTimeout(reloadProjects, 600);
    });
    const iv = setInterval(reloadProjects, 30000);
    return () => {
      off();
      clearInterval(iv);
      clearTimeout(t);
    };
  }, [c, reloadProjects]);

  if (!settings.data || !projects.data) return <div className="center-page dk" />;
  const list = projects.data.projects;
  const ctx = { projects: list, reload: projects.reload };
  if (!settings.data.onboarded && list.length === 0) {
    return (
      <ProjectsContext.Provider value={ctx}>
        <Onboarding
          onDone={async (projectId) => {
            const s = await c.call("settingsGet", {}, "settings");
            await c.request("settingsSet", { ...s, onboarded: true });
            projects.reload();
            settings.reload();
            navigate(`/p/${projectId}`, true);
          }}
        />
      </ProjectsContext.Provider>
    );
  }
  return (
    <ProjectsContext.Provider value={ctx}>
      <Shell />
    </ProjectsContext.Provider>
  );
}

function Onboarding({ onDone }: { onDone: (project: string) => void }) {
  const [step, setStep] = useState<"connect" | "pair" | "project">("connect");
  if (step === "connect") return <ConnectScreen onContinue={() => setStep("pair")} />;
  if (step === "pair")
    return <PairScreen onBack={() => setStep("connect")} onContinue={() => setStep("project")} />;
  return (
    <div className="center-page dk">
      <NewProjectSheet standalone onCreated={(id) => onDone(id)} onClose={() => setStep("pair")} />
    </div>
  );
}

function Shell() {
  const path = usePath();
  const wide = useWide();
  const { projects } = useProjects();
  const conn = useConnection();
  const [newProject, setNewProject] = useState(false);
  const { refresh } = useAuth();
  useEffect(() => {
    if (conn === "signed_out") void refresh();
  }, [conn, refresh]);

  // Home: on a wide screen the first project's chat, on a phone the Projects list.
  useEffect(() => {
    if (path === "/" && wide && projects[0]) navigate(`/p/${projects[0].id}`, true);
  }, [path, wide, projects]);

  const [side, setSide] = useState(() => localGet("side") !== "hidden");
  const toggleSide = useCallback(() => {
    setSide((v) => {
      localSet("side", v ? "hidden" : "shown");
      return !v;
    });
  }, []);
  const project = projects.find((p) => path === `/p/${p.id}` || path.startsWith(`/p/${p.id}/`))?.id;
  useShortcuts({ project, onNewProject: () => setNewProject(true), onToggleSide: toggleSide });

  const r = route(path, () => setNewProject(true));
  return (
    <div className={`app dk ${side ? "" : "noside"}`}>
      {side ? (
        <Sidebar path={path} onNewProject={() => setNewProject(true)} onHide={toggleSide} />
      ) : (
        wide && (
          <button
            type="button"
            className="sbt floating"
            aria-label="Show Sidebar"
            title="Show Sidebar"
            onClick={toggleSide}
          >
            <Icon name="sidebar" />
          </button>
        )
      )}
      <main className="mmain" data-testid="main">
        {conn === "offline" && (
          <p className="t-fn l2" style={{ textAlign: "center", padding: 4 }} data-testid="offline">
            Reconnecting…
          </p>
        )}
        {r}
      </main>
      <TabBar path={path} />
      {newProject && (
        <NewProjectSheet
          onCreated={(id) => {
            setNewProject(false);
            navigate(`/p/${id}`);
          }}
          onClose={() => setNewProject(false)}
        />
      )}
    </div>
  );
}

function route(path: string, onNewProject: () => void) {
  let m: Record<string, string> | null;
  if ((m = match("/p/:project", path))) return <ChatScreen key={m.project} project={m.project as string} />;
  if ((m = match("/p/:project/threads", path))) return <ThreadsScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules", path))) return <SchedulesScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules/:id", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} />;
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} run={m.run} />;
  if ((m = match("/p/:project/library", path))) return <LibraryScreen project={m.project as string} />;
  if ((m = match("/library", path))) return <LibraryScreen />;
  if ((m = match("/t/:thread", path))) return <ThreadScreen key={m.thread} id={m.thread as string} />;
  if ((m = match("/t/:thread/takeover", path))) return <TakeoverScreen id={m.thread as string} />;
  if ((m = match("/inbox", path))) return <InboxScreen />;
  if ((m = match("/inbox/:id", path))) return <InboxScreen id={m.id} />;
  if ((m = match("/machines", path))) return <MachinesScreen />;
  if ((m = match("/machines/:id", path))) return <MachinesScreen id={m.id} />;
  if ((m = match("/agents", path))) return <AgentsScreen />;
  if ((m = match("/agents/:id", path))) return <AgentsScreen id={m.id} />;
  if ((m = match("/credentials", path))) return <CredentialsScreen />;
  if ((m = match("/credentials/:key", path))) return <CredentialsScreen sel={m.key} />;
  if ((m = match("/settings", path))) return <SettingsScreen />;
  if ((m = match("/settings/:tab", path))) return <SettingsScreen tab={m.tab} />;
  if ((m = match("/search", path))) return <SearchScreen />;
  return <ProjectsScreen onNewProject={onNewProject} />;
}

/** Lean sidebar v2.1 (design/native-sidebar-spec.md): actions, then the projects, then the account. No thread list. */
function Sidebar({
  path,
  onNewProject,
  onHide,
}: {
  path: string;
  onNewProject: () => void;
  onHide: () => void;
}) {
  const { projects } = useProjects();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const threadProject = useThreadProject(path);
  const open =
    projects.find((p) => path === `/p/${p.id}` || path.startsWith(`/p/${p.id}/`))?.id ?? threadProject;
  const badge = inbox.pending.length + inbox.logins.length;
  const action = (
    to: string,
    icon: IconName,
    label: string,
    opts: { extra?: React.ReactNode; on?: boolean; onClick?: () => void; testId?: string } = {},
  ) => (
    <a
      href={to}
      className={(opts.on ?? (path === to || path.startsWith(`${to}/`))) ? "on" : ""}
      onClick={(e) => {
        e.preventDefault();
        if (opts.onClick) opts.onClick();
        else navigate(to);
      }}
      data-testid={opts.testId ?? `side-${label.toLowerCase()}`}
    >
      <Icon name={icon} />
      <span>{label}</span>
      {opts.extra}
    </a>
  );
  return (
    <nav className="side lean" aria-label="Sidebar" data-testid="sidebar">
      <button type="button" className="sbt" aria-label="Hide Sidebar" title="Hide Sidebar" onClick={onHide}>
        <Icon name="sidebar" />
      </button>
      {action("#new", "compose", "New Project", { on: false, onClick: onNewProject, testId: "new-project" })}
      {action("/search", "search", "Search")}
      {action("/inbox", "inbox", "Inbox", {
        extra:
          badge > 0 ? (
            <span className="badge" data-testid="inbox-badge">
              {badge}
            </span>
          ) : undefined,
      })}
      {action("/machines", "monitor", "Machines")}
      {action("/agents", "code", "Agents")}
      {action("/credentials", "key", "Credentials")}
      <div className="h">Projects</div>
      <div className="plist">
        {projects.map((p) => (
          <ProjectLink key={p.id} p={p} on={p.id === open} />
        ))}
      </div>
      <AccountFooter on={path.startsWith("/settings")} />
    </nav>
  );
}

function ProjectLink({ p, on }: { p: Project; on: boolean }) {
  const look = projectLook(p.id, p.icon, p.color);
  const Glyph = projectIcons[look.icon];
  return (
    <a
      href={`/p/${p.id}`}
      className={`t ${on ? "on" : ""}`}
      aria-current={on ? "page" : undefined}
      onClick={(e) => {
        e.preventDefault();
        navigate(`/p/${p.id}`);
      }}
      data-testid="project-row"
    >
      {Glyph && (
        <Glyph className="pi" size={17} strokeWidth={1.65} color={projectColors[look.color]} aria-hidden />
      )}
      <span>{p.name}</span>
      {p.activeThreads > 0 && <span className="spin st" data-testid="project-working" />}
    </a>
  );
}

/** The pinned account row: avatar, name, and a menu with Settings, Machines and Sign Out. */
function AccountFooter({ on }: { on: boolean }) {
  const { auth } = useAuth();
  const [open, setOpen] = useState(false);
  useEffect(() => {
    if (!open) return;
    const close = () => setOpen(false);
    const t = setTimeout(() => window.addEventListener("click", close), 0);
    return () => {
      clearTimeout(t);
      window.removeEventListener("click", close);
    };
  }, [open]);
  const item = (label: string, run: () => void, testId?: string) => (
    <div
      role="menuitem"
      tabIndex={-1}
      onClick={() => {
        setOpen(false);
        run();
      }}
      onKeyDown={(e) => {
        if (e.key === "Enter") run();
      }}
      data-testid={testId}
    >
      {label}
    </div>
  );
  return (
    <div className="foot-wrap">
      {open && (
        <div className="mmenu acct" role="menu" style={{ left: 0, right: 0, bottom: "calc(100% + 6px)" }}>
          {item("Settings", () => navigate("/settings"), "side-settings")}
          {item("Machines", () => navigate("/machines"))}
          {item("Usage", () => navigate("/agents"), "menu-usage")}
          {item(
            "Sign Out",
            async () => {
              await signOut();
              location.href = "/";
            },
            "menu-sign-out",
          )}
        </div>
      )}
      <button
        type="button"
        className={`foot ${on ? "on" : ""}`}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        data-testid="account-menu"
      >
        <span className="av">{initials(auth.name)}</span>
        <span>{auth.name}</span>
        <Icon name="updown" size="xs" className="l3" />
      </button>
    </div>
  );
}

function useThreadProject(path: string): string | undefined {
  const c = useClient();
  const m = match("/t/:thread", path) ?? match("/t/:thread/takeover", path);
  if (!m) return undefined;
  return c.core.thread(m.thread as string).thread?.project;
}

/** The phone tab bar shows on the top-level screens only (as on the iPhone boards). */
const tabPaths = ["/", "/inbox", "/library", "/settings", "/machines", "/agents", "/credentials", "/search"];

function TabBar({ path }: { path: string }) {
  if (!tabPaths.includes(path)) return null;
  return <Tabs path={path} />;
}

function Tabs({ path }: { path: string }) {
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const badge = inbox.pending.length + inbox.logins.length;
  const tab = (to: string, icon: "chat" | "inbox" | "doc", label: string, on: boolean, b?: number) => (
    <button type="button" className={`tab ${on ? "on" : ""}`} onClick={() => navigate(to)} aria-label={label}>
      <Icon name={icon} />
      {label}
      {b ? <span className="badge">{b}</span> : null}
    </button>
  );
  const inboxOn = path.startsWith("/inbox");
  const libOn = path.endsWith("/library");
  return (
    <div className="tabsbar">
      <div className="tabs glass">
        {tab("/", "chat", "Projects", !inboxOn && !libOn)}
        {tab("/inbox", "inbox", "Inbox", inboxOn, badge)}
        {tab("/library", "doc", "Library", libOn)}
      </div>
      <button type="button" className="tsearch glass" aria-label="Search" onClick={() => navigate("/search")}>
        <Icon name="search" />
      </button>
    </div>
  );
}

function localGet(k: string): string | null {
  try {
    return localStorage.getItem(k);
  } catch {
    return null;
  }
}

function localSet(k: string, v: string) {
  try {
    localStorage.setItem(k, v);
  } catch {}
}

/**
 * Desktop shortcuts (sidebar spec): ⌘N New Project, ⌘K Search, ⌘1–⌘4 the project's Chat, Threads, Schedules and
 * Library, ⌃⌘S the sidebar. Ctrl stands in for ⌘ on Windows and Linux. Browsers keep some of these for themselves;
 * the Tauri app gets all of them.
 */
function useShortcuts({
  project,
  onNewProject,
  onToggleSide,
}: {
  project?: string;
  onNewProject: () => void;
  onToggleSide: () => void;
}) {
  const last = useRef<string | undefined>(project);
  if (project) last.current = project;
  useEffect(() => {
    const pages = ["", "/threads", "/schedules", "/library"];
    const f = (e: KeyboardEvent) => {
      const mac = /Mac|iPhone|iPad/.test(navigator.platform);
      const mod = mac ? e.metaKey : e.ctrlKey;
      if (!mod || e.altKey) return;
      const k = e.key.toLowerCase();
      if (k === "s" && (mac ? e.ctrlKey : e.shiftKey)) {
        e.preventDefault();
        onToggleSide();
        return;
      }
      if (e.shiftKey || (mac && e.ctrlKey)) return;
      if (k === "n") {
        e.preventDefault();
        onNewProject();
      } else if (k === "k") {
        e.preventDefault();
        navigate("/search");
      } else if (/^[1-4]$/.test(k) && last.current) {
        e.preventDefault();
        navigate(`/p/${last.current}${pages[Number(k) - 1]}`);
      }
    };
    window.addEventListener("keydown", f);
    return () => window.removeEventListener("keydown", f);
  }, [onNewProject, onToggleSide]);
}
