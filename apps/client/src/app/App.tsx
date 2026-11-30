import { type AuthState, authState, Client } from "@app/client";
import { Icon, Toast } from "@app/ui";
import { useCallback, useEffect, useMemo, useState } from "react";
import { AgentsScreen } from "../features/agents/index.ts";
import { ChatScreen } from "../features/chat/index.ts";
import { CredentialsScreen } from "../features/credentials/index.ts";
import { ChangePage, DiffPage, DiffWindow } from "../features/git/index.ts";
import { InboxScreen } from "../features/inbox/index.ts";
import { LibraryScreen } from "../features/library/index.ts";
import { MachinesScreen } from "../features/machines/index.ts";
import {
  ConnectScreen,
  NewProjectSheet,
  PairScreen,
  PasskeyStep,
  SignInScreen,
  WelcomeScreen,
} from "../features/onboarding/index.ts";
import { CoordinatorScreen, ProjectsScreen } from "../features/projects/index.ts";
import { SchedulesScreen } from "../features/schedules/index.ts";
import { SearchScreen } from "../features/search/index.ts";
import { SettingsScreen } from "../features/settings/index.ts";
import { TakeoverScreen, ThreadScreen } from "../features/thread/index.ts";
import { ThreadsScreen } from "../features/threads/index.ts";
import { AuthContext, useAuth } from "../hooks/useAuth.ts";
import { ClientContext, useClient, useConnection, useLoad, useView } from "../hooks/useClient.ts";
import { ProjectsContext, useProjects } from "../hooks/useProjects.ts";
import { useWide } from "../hooks/useWide.ts";
import { initials } from "../lib/format.ts";
import { match, navigate, usePath } from "../lib/router.ts";
import { useToast } from "../lib/toast.ts";
import { gitRoute } from "./gitRoute.ts";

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
  const authCtx = useMemo(() => (auth ? { auth, refresh } : null), [auth, refresh]);
  if (!auth || !authCtx) return <div className="center-page dk" />;
  if (!auth.signedIn) {
    if (auth.needPasskey) return <PasskeyStep onDone={refresh} />;
    return <SignedOut auth={auth} setup={hash.setup} error={error} onSignedIn={refresh} />;
  }
  if (!client) return <div className="center-page dk" />;
  return (
    <ClientContext.Provider value={client}>
      <AuthContext.Provider value={authCtx}>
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
  // Chat activity changes project counts and a computer going on or offline changes a coordinator's state;
  // refresh the list then (cheap) and every half minute.
  const reloadProjects = projects.reload;
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
    const off = c.onChange((s) => {
      if (!s.startsWith("chat:") && s !== "inbox" && s !== "fleet") return;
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

  const list = projects.data?.projects;
  const ctx = useMemo(() => ({ projects: list ?? [], reload: reloadProjects }), [list, reloadProjects]);
  if (!settings.data || !list) return <div className="center-page dk" />;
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

  const r = route(path, wide, () => setNewProject(true));
  return (
    <div className="app dk">
      <Sidebar path={path} onNewProject={() => setNewProject(true)} />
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
          onAddMachine={() => {
            setNewProject(false);
            navigate("/machines");
          }}
        />
      )}
    </div>
  );
}

function route(path: string, wide: boolean, onNewProject: () => void) {
  let m: Record<string, string> | null;
  const g = gitRoute(path);
  if (g) {
    if (wide && g.files) return <DiffWindow place={g.place} path={g.path} />;
    if (!wide && g.path) return <DiffPage place={g.place} path={g.path} />;
    if (!wide) return <ChangePage place={g.place} />;
    const pane = <ChangePage key={path} place={g.place} pane />;
    return g.thread ? (
      <ThreadScreen key={g.thread} id={g.thread} pane={pane} />
    ) : (
      <ChatScreen key={g.project} project={g.project} pane={pane} />
    );
  }
  if ((m = match("/p/:project", path))) return <ChatScreen key={m.project} project={m.project as string} />;
  if ((m = match("/p/:project/coordinator", path)))
    return <CoordinatorScreen project={m.project as string} />;
  if ((m = match("/p/:project/threads", path))) return <ThreadsScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules", path))) return <SchedulesScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules/:id", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} />;
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} run={m.run} />;
  if ((m = match("/p/:project/library", path))) return <LibraryScreen project={m.project} />;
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

function Sidebar({ path, onNewProject }: { path: string; onNewProject: () => void }) {
  const { projects } = useProjects();
  const { auth } = useAuth();
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), [path]);
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [path]);
  const open =
    projects.find((p) => path.startsWith(`/p/${p.id}`))?.id ??
    (path.startsWith("/t/") ? undefined : undefined);
  const threadProject = useThreadProject(path);
  const active = open ?? threadProject ?? projects[0]?.id;
  const badge =
    inbox.pending.length + inbox.logins.length + inbox.questions.filter((q) => q.from !== "policy").length;
  const a = (to: string, label: string, extra?: React.ReactNode, cls = "") => (
    <a
      href={to}
      className={`${path === to ? "on" : ""} ${cls}`}
      onClick={(e) => {
        e.preventDefault();
        navigate(to);
      }}
    >
      {label}
      {extra}
    </a>
  );
  return (
    <nav className="side glass-side" aria-label="Sidebar" data-testid="sidebar">
      <div style={{ height: 30 }} />
      {projects.map((p) => {
        const isOpen = p.id === active;
        return (
          <div key={p.id} className="col" style={{ gap: 2 }}>
            <a
              href={`/p/${p.id}`}
              className="proj"
              onClick={(e) => {
                e.preventDefault();
                navigate(`/p/${p.id}`);
              }}
            >
              <Icon name={isOpen ? "chevD" : "chevR"} size="xs" />
              {p.name}
              {p.openThreads > 0 && <span className="n">{p.openThreads}</span>}
            </a>
            {isOpen && (
              <>
                {a(`/p/${p.id}`, "Chat", undefined, "sub")}
                {a(`/p/${p.id}/threads`, "Threads", undefined, "sub")}
                {a(`/p/${p.id}/schedules`, "Schedules", undefined, "sub")}
                {a(`/p/${p.id}/library`, "Library", undefined, "sub")}
              </>
            )}
          </div>
        );
      })}
      <a
        href="#new"
        className="muted"
        onClick={(e) => {
          e.preventDefault();
          onNewProject();
        }}
        data-testid="new-project"
      >
        New Project
      </a>
      <div style={{ height: 14 }} />
      {a(
        "/inbox",
        "Inbox",
        badge > 0 ? (
          <span className="badge" data-testid="inbox-badge">
            {badge}
          </span>
        ) : undefined,
      )}
      <div style={{ height: 10 }} />
      {a(
        "/machines",
        "Machines",
        <span className="n">{fleet.machines.filter((m) => m.status === "approved").length}</span>,
      )}
      {a("/agents", "Agents", <span className="n">{agents.data?.agents.length ?? ""}</span>)}
      {a("/credentials", "Credentials", <span className="n">{creds.data?.credentials.length ?? ""}</span>)}
      <span className="sp" />
      <a
        href="/settings"
        style={{ height: 44 }}
        className={path.startsWith("/settings") ? "on" : ""}
        onClick={(e) => {
          e.preventDefault();
          navigate("/settings");
        }}
      >
        <span
          style={{
            width: 26,
            height: 26,
            borderRadius: "50%",
            background: "var(--bg4)",
            display: "grid",
            placeItems: "center",
            fontSize: 11,
            fontWeight: 600,
          }}
        >
          {initials(auth.name)}
        </span>
        <span>{auth.name}</span>
      </a>
    </nav>
  );
}

function useThreadProject(path: string): string | undefined {
  const c = useClient();
  const m = match("/t/:thread", path) ?? match("/t/:thread/takeover", path);
  if (!m) return undefined;
  return c.core.thread(m.thread as string).thread?.project;
}

/** The phone tab bar shows on the top-level screens only (as on the iPhone boards). */
const tabPaths = new Set([
  "/",
  "/inbox",
  "/library",
  "/settings",
  "/machines",
  "/agents",
  "/credentials",
  "/search",
]);

function TabBar({ path }: { path: string }) {
  if (!tabPaths.has(path)) return null;
  return <Tabs path={path} />;
}

function tab(to: string, icon: "chat" | "inbox" | "doc", label: string, on: boolean, b?: number) {
  return (
    <button type="button" className={`tab ${on ? "on" : ""}`} onClick={() => navigate(to)} aria-label={label}>
      <Icon name={icon} />
      {label}
      {b ? <span className="badge">{b}</span> : null}
    </button>
  );
}

function Tabs({ path }: { path: string }) {
  const inbox = useView(["inbox"], (c) => c.core.inbox());
  const badge =
    inbox.pending.length + inbox.logins.length + inbox.questions.filter((q) => q.from !== "policy").length;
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
