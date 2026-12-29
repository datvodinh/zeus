import { type AuthState, authState, Client } from "@app/client";
import { Light, useDesk } from "@app/ui";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Face } from "../components/glass/index.ts";
import { useAgentsAhead } from "../features/agents/index.ts";
import { NewProject } from "../features/new-project/index.ts";
import {
  NoOwnerScreen,
  PasskeyStep,
  RecoverScreen,
  RecoveryCodes,
  SignInScreen,
  WelcomeScreen,
} from "../features/onboarding/index.ts";
import { useDeletedProjects } from "../features/projects/index.ts";
import { useSchedulesAhead } from "../features/schedules/index.ts";
import { useEdgeBack } from "../hooks/page/useEdgeBack.ts";
import { AuthContext, useAuth } from "../hooks/useAuth.ts";
import { ClientContext, useClient, useConnection, useLoad } from "../hooks/useClient.ts";
import { ProjectsContext, useProjects } from "../hooks/useProjects.ts";
import { useSettings } from "../hooks/useSettings.ts";
import { isTab, navigate, usePath } from "../lib/router.ts";
import { keepZone, zoneToTake } from "../lib/settings/zone.ts";
import { useToast, useToastSeat } from "../lib/toast.ts";
import { FirstSteps } from "./FirstSteps.tsx";
import { Hosts } from "./Hosts.tsx";
import { MacShell } from "./mac/MacShell.tsx";
import { movedTo } from "./movedTo.ts";
import { PhoneTabs } from "./PhoneTabs.tsx";
import { phoneRoute } from "./phoneRoutes.tsx";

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
  // The server may be starting again when the page opens: it is asked until it answers.
  useEffect(() => {
    if (auth) return;
    let next: ReturnType<typeof setTimeout> | undefined;
    let live = true;
    const ask = async () => {
      const state = await authState().catch(() => null);
      if (!live) return;
      if (state) setAuth(state);
      else next = setTimeout(() => void ask(), 2000);
    };
    void ask();
    return () => {
      live = false;
      clearTimeout(next);
    };
  }, [auth]);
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
  const at = useToastSeat() ?? undefined;
  const lead = t?.look && <Face look={t.look} size={24} />;
  return t && <Light key={t.id} text={t.text} action={t.action} onAction={t.onAction} {...{ at, lead }} />;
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
  if (!auth || !authCtx) return <div className="page" />;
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
  if (!client) return <div className="page" />;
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
  const [codes, setCodes] = useState<string[]>();
  if (codes) return <RecoveryCodes codes={codes} onContinue={onSignedIn} />;
  if (!auth.setup) return <SignInScreen auth={auth} initialError={error} onSignedIn={onSignedIn} />;
  if (!setup) return <NoOwnerScreen error={error} />;
  return (
    <WelcomeScreen
      auth={auth}
      setup={setup}
      initialError={error}
      onClaimed={(made) => (made.length > 0 ? setCodes(made) : onSignedIn())}
      onSignedIn={onSignedIn}
    />
  );
}

function Signed() {
  const c = useClient();
  const { s: settings, put } = useSettings();
  const loaded = !!settings;
  const zone = settings && zoneToTake(settings.timeZone);
  useEffect(() => {
    if (zone)
      put({ timeZone: zone }).then(
        () => keepZone(zone),
        () => {},
      );
    else if (loaded) keepZone();
  }, [zone, loaded, put]);
  useSchedulesAhead();
  useAgentsAhead();
  const projects = useLoad((c) => c.call("projectList", {}, "projects"), []);
  const archived = useLoad((c) => c.call("projectList", { archived: true }, "projects"), []);
  const reloadActive = projects.reload;
  const reloadArchived = archived.reload;
  const reloadProjects = useCallback(() => {
    reloadActive();
    reloadArchived();
  }, [reloadActive, reloadArchived]);
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
    const off = c.onChange((s) => {
      if (!s.startsWith("chat:") && s !== "inbox" && s !== "fleet" && s !== "projects") return;
      clearTimeout(t);
      t = setTimeout(reloadProjects, 600);
    });
    const iv = setInterval(reloadProjects, 30000);
    const unwatch = c.watch(["projects"]);
    return () => {
      unwatch();
      off();
      clearInterval(iv);
      clearTimeout(t);
    };
  }, [c, reloadProjects]);

  const list = projects.data?.projects;
  const archivedList = archived.data?.projects;
  const ctx = useMemo(
    () => ({ projects: list ?? [], archived: archivedList ?? [], reload: reloadProjects }),
    [list, archivedList, reloadProjects],
  );
  if (!settings || !list) return <div className="page" />;
  if (!settings.onboarded && list.length === 0) {
    return (
      <ProjectsContext.Provider value={ctx}>
        <FirstSteps
          onDone={async (projectId) => {
            await put({ onboarded: true });
            projects.reload();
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

function Shell() {
  const path = usePath();
  const wide = useDesk();
  const { projects } = useProjects();
  const conn = useConnection();
  const [newProject, setNewProject] = useState(false);
  const { refresh } = useAuth();
  useDeletedProjects();
  useEdgeBack(!wide && !isTab(path));
  useEffect(() => {
    if (conn === "signed_out") void refresh();
  }, [conn, refresh]);
  useEffect(() => {
    const last = projects.find((p) => p.id === localStorage.getItem("lastProject")) ?? projects[0];
    if (path === "/" && wide && last) navigate(`/p/${last.id}`, true);
  }, [path, wide, projects]);
  const moved = movedTo(path) ?? (!wide && path === "/library" ? "/" : undefined);
  useEffect(() => {
    if (moved) navigate(moved, true);
  }, [moved]);

  const sheet = newProject && (
    <NewProject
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
      <>
        <MacShell path={moved ?? path} onNewProject={() => setNewProject(true)} />
        {sheet}
        <Hosts />
      </>
    );
  return (
    <div className="phone">
      <main data-testid="main">{phoneRoute(moved ?? path, () => setNewProject(true))}</main>
      <PhoneTabs path={path} />
      {sheet}
      <Hosts />
    </div>
  );
}
