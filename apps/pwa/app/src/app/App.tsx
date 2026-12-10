import { type AuthState, authState, Client } from "@app/client";
import { Icon, Toast } from "@app/ui";
import { useCallback, useEffect, useMemo, useState } from "react";
import { ContextMenuHost } from "../components/menu/ContextMenu.tsx";
import { ChatScreen } from "../features/chat/index.ts";
import { CredentialsScreen } from "../features/credentials/index.ts";
import { FilesScreen } from "../features/files/index.ts";
import { GettingStarted } from "../features/getting-started/index.ts";
import { ChangePage, DiffPage } from "../features/git/index.ts";
import { InboxScreen, useInboxCount } from "../features/inbox/index.ts";
import { LibraryScreen } from "../features/library/index.ts";
import { MachineEditorScreen, MachinesScreen } from "../features/machines/index.ts";
import {
  AddPasskeyStep,
  ConnectScreen,
  NewProjectSheet,
  NoOwnerScreen,
  OnbStep,
  PairScreen,
  PasskeyStep,
  RecoverScreen,
  RecoveryCodes,
  SignInScreen,
  WelcomeScreen,
} from "../features/onboarding/index.ts";
import { CoordinatorScreen, ProjectsScreen } from "../features/projects/index.ts";
import { SchedulesScreen } from "../features/schedules/index.ts";
import { SearchScreen } from "../features/search/index.ts";
import { AgentsScreen, SettingsScreen } from "../features/settings/index.ts";
import { TakeoverScreen, ThreadScreen } from "../features/thread/index.ts";
import { ThreadsScreen } from "../features/threads/index.ts";
import { ForwardHost } from "../feed/actions/ForwardSheet.tsx";
import { AuthContext, useAuth } from "../hooks/useAuth.ts";
import { ClientContext, useClient, useConnection, useLoad } from "../hooks/useClient.ts";
import { useEdgeBack } from "../hooks/useEdgeBack.ts";
import { ProjectsContext, useProjects } from "../hooks/useProjects.ts";
import { useWideWindow as useWide } from "../hooks/useWide.ts";
import { match, navigate, usePath } from "../lib/router.ts";
import { useToast } from "../lib/toast.ts";
import { gitRoute } from "./gitRoute.ts";
import { MacShell } from "./mac/MacShell.tsx";
import { movedTo } from "./mac/routes.tsx";

// One-time values from the URL fragment: #setup=<token> (claim link), #recover=<token> (owner link),
// #auth=<result> (OAuth return).
type Hash = { setup?: string; auth?: string };
function readHash(): Hash {
  const h = new URLSearchParams(location.hash.slice(1));
  const setup = h.get("setup") ?? undefined;
  const recover = h.get("recover") ?? undefined;
  const auth = h.get("auth") ?? undefined;
  if (setup) sessionStorage.setItem("setup", setup);
  if (recover) sessionStorage.setItem("recover", recover);
  if (setup || recover || auth) history.replaceState(null, "", location.pathname + location.search);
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
      if (/^#(setup|recover|auth)=/.test(location.hash)) location.reload();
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
  hash: Hash;
  error: string;
  refresh: () => Promise<void>;
  client: Client | null;
}) {
  const authCtx = useMemo(() => (auth ? { auth, refresh } : null), [auth, refresh]);
  if (!auth || !authCtx) return <div className="center-page dk" />;
  if (!auth.signedIn) {
    const recover = sessionStorage.getItem("recover");
    if (recover && !auth.setup) {
      const done = () => {
        sessionStorage.removeItem("recover");
        void refresh();
      };
      return <RecoverScreen token={recover} onDone={done} />;
    }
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
  const [codes, setCodes] = useState<string[] | null>(null);
  if (codes) return <RecoveryCodes codes={codes} onContinue={onSignedIn} />;
  // No owner and no setup link: nothing to sign in to, so no sign-in field.
  if (auth.setup && !setup) return <NoOwnerScreen error={error} />;
  if (step === "welcome" && setup)
    return <WelcomeScreen auth={auth} setup={setup} onEmail={() => setStep("signin")} onClaimed={setCodes} />;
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
  // Chat activity changes project counts, a computer going on or offline changes a coordinator's state, and a page
  // that watches the projects stream hears of the rest; refresh the list then (cheap) and every half minute.
  const reloadProjects = projects.reload;
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
    const off = c.onChange((s) => {
      if (!s.startsWith("chat:") && s !== "inbox" && s !== "fleet" && s !== "projects") return;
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
            navigate(projectId ? `/p/${projectId}` : "/", true);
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

const onbSteps = { passkey: 2, connect: 3, pair: 4, project: 5 } as const;

/** Onboarding's steps; Skip on Pair or New Project finishes it with no project, into Getting started. */
function Onboarding({ onDone }: { onDone: (project?: string) => void }) {
  const { auth, refresh } = useAuth();
  // An owner with no passkey and no recovery codes owes the passkey step (a passkey claim has done it).
  const [step, setStep] = useState<keyof typeof onbSteps>(
    auth.passkeys === 0 && !auth.recoveryCodes ? "passkey" : "connect",
  );
  return <OnbStep value={onbSteps[step]}>{onboardingStep(step, setStep, refresh, onDone)}</OnbStep>;
}

function onboardingStep(
  step: keyof typeof onbSteps,
  setStep: (s: keyof typeof onbSteps) => void,
  refresh: () => Promise<void>,
  onDone: (project?: string) => void,
) {
  if (step === "passkey")
    return <AddPasskeyStep onDone={() => void refresh().then(() => setStep("connect"))} />;
  if (step === "connect") return <ConnectScreen onContinue={() => setStep("pair")} />;
  if (step === "pair")
    return (
      <PairScreen
        onBack={() => setStep("connect")}
        onContinue={() => setStep("project")}
        onSkip={() => onDone()}
      />
    );
  return (
    <div className="center-page dk">
      <NewProjectSheet
        standalone
        onCreated={(id) => onDone(id)}
        onClose={() => setStep("pair")}
        onLater={() => onDone()}
      />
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
  useEdgeBack(!wide && !tabPaths.has(path));
  useEffect(() => {
    if (conn === "signed_out") void refresh();
  }, [conn, refresh]);

  // Home: on a wide screen the last project's chat, on a phone the Projects list.
  useEffect(() => {
    const last = projects.find((p) => p.id === localStorage.getItem("lastProject")) ?? projects[0];
    if (path === "/" && wide && last) navigate(`/p/${last.id}`, true);
  }, [path, wide, projects]);

  // An address from before the sections were renamed opens the page it named.
  const moved = movedTo(path);
  useEffect(() => {
    if (moved) navigate(moved, true);
  }, [moved]);

  const sheet = newProject && (
    <NewProjectSheet
      onCreated={(id) => {
        setNewProject(false);
        navigate(`/p/${id}`);
      }}
      onClose={() => setNewProject(false)}
      onAddMachine={() => {
        setNewProject(false);
        navigate("/machines/new");
      }}
    />
  );
  if (wide)
    return (
      <div className="app dk">
        <MacShell path={moved ?? path} onNewProject={() => setNewProject(true)} />
        {sheet}
        <ForwardHost />
        <ContextMenuHost />
      </div>
    );
  const r = route(moved ?? path, () => setNewProject(true));
  return (
    <div className="app dk">
      <main className="mmain" data-testid="main">
        {conn === "offline" && (
          <p className="t-fn l2" style={{ textAlign: "center", padding: 4 }} data-testid="offline">
            Reconnecting…
          </p>
        )}
        {r}
      </main>
      <TabBar path={path} />
      {sheet}
      <ForwardHost />
      <ContextMenuHost />
    </div>
  );
}

/** The phone's pages (the iPhone layout under 700 wide). */
function route(path: string, onNewProject: () => void) {
  let m: Record<string, string> | null;
  const g = gitRoute(path);
  if (g) return g.path ? <DiffPage place={g.place} path={g.path} /> : <ChangePage place={g.place} />;
  if ((m = match("/p/:project", path))) return <ChatScreen key={m.project} project={m.project as string} />;
  if ((m = match("/p/:project/coordinator", path)))
    return <CoordinatorScreen project={m.project as string} />;
  if ((m = match("/p/:project/threads", path))) return <ThreadsScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules", path))) return <SchedulesScreen project={m.project as string} />;
  if ((m = match("/p/:project/schedules/:id", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} />;
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} run={m.run} />;
  if ((m = match("/p/:project/artifacts/assets", path))) return <LibraryScreen project={m.project} />;
  if ((m = match("/p/:project/artifacts/files", path)))
    return <FilesScreen key={m.project} project={m.project as string} />;
  if ((m = match("/library", path))) return <LibraryScreen />;
  if ((m = match("/t/:thread", path))) return <ThreadScreen key={m.thread} id={m.thread as string} />;
  if ((m = match("/t/:thread/takeover", path))) return <TakeoverScreen id={m.thread as string} />;
  if ((m = match("/inbox", path))) return <InboxScreen />;
  if ((m = match("/inbox/:id", path))) return <InboxScreen id={m.id} />;
  if ((m = match("/machines", path))) return <MachinesScreen />;
  if ((m = match("/machines/new", path))) return <MachinesScreen key="new" adding />;
  if ((m = match("/machines/agents", path))) return <AgentsScreen />;
  if ((m = match("/machines/agents/:id", path))) return <AgentsScreen id={m.id} />;
  if ((m = match("/machines/credentials", path))) return <CredentialsScreen />;
  if ((m = match("/machines/credentials/:key", path))) return <CredentialsScreen sel={m.key} />;
  if ((m = match("/machines/:id", path))) return <MachinesScreen id={m.id} />;
  if ((m = match("/machines/:id/editor", path))) return <MachineEditorScreen id={m.id ?? ""} />;
  if ((m = match("/settings", path))) return <SettingsScreen />;
  if ((m = match("/settings/:tab", path))) return <SettingsScreen tab={m.tab} />;
  if ((m = match("/settings/:tab/:id", path))) return <SettingsScreen tab={m.tab} id={m.id} />;
  if ((m = match("/search", path))) return <SearchScreen />;
  return <ProjectsScreen onNewProject={onNewProject} head={<GettingStarted onNewProject={onNewProject} />} />;
}

/** The phone tab bar shows on the top-level screens only (as on the iPhone boards). */
const tabPaths = new Set(["/", "/inbox", "/library", "/settings", "/machines", "/search"]);

function TabBar({ path }: { path: string }) {
  if (!tabPaths.has(path)) return null;
  return <Tabs path={path} />;
}

function tab(to: string, icon: "chat" | "inbox" | "doc", label: string, on: boolean, b?: number) {
  return (
    <button type="button" className={`tab ${on ? "on" : ""}`} onClick={() => navigate(to)} aria-label={label}>
      <Icon name={icon} />
      {label}
      {b ? (
        <span className="badge" data-testid={`${icon}-badge`}>
          {b}
        </span>
      ) : null}
    </button>
  );
}

function Tabs({ path }: { path: string }) {
  const badge = useInboxCount();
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
