import { type AuthState, authState, Client, signOut } from "@app/client";
import { Light, useDesk } from "@app/ui";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Face } from "../components/glass/index.ts";
import { useAgentsAhead } from "../features/agents/index.ts";
import { NewProject } from "../features/new-project/index.ts";
import {
  Doorway,
  NoOwnerScreen,
  PasskeyStep,
  RecoverScreen,
  RecoveryCodes,
  SignInScreen,
  useDoor,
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

/** What the page knows of the server while the browser comes back from a provider. */
const arriving: AuthState = {
  setup: false,
  signedIn: false,
  name: "",
  providers: { email: false, github: true, apple: false },
};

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

  const recovers = sessionStorage.getItem("recover");
  const atGate = !!auth && !auth.setup && !auth.needPasskey && !recovers;
  const comes = hash.auth === "ok";
  const goHome = useRef(false);
  const onOut = useCallback(() => {
    if (goHome.current) navigate("/", true);
    goHome.current = false;
  }, []);
  const { door, onReady } = useDoor(auth?.signedIn, comes, atGate, onOut);
  const leave = useCallback(async () => {
    await signOut();
    goHome.current = true;
    await refresh();
  }, [refresh]);

  const inside = !!auth?.signedIn || door === "leaves";
  useEffect(() => {
    if (!inside) return;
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
  }, [inside]);
  // Who was signed in stays on the page until it has left the window.
  const [owner, setOwner] = useState<AuthState | null>(null);
  if (auth?.signedIn && owner !== auth) setOwner(auth);

  const arrives = !auth && comes;
  const gate = arrives || (atGate && !auth.signedIn) || (inside && door !== "in");
  return (
    <>
      {gate && (
        <SignInScreen
          auth={auth ?? arriving}
          initialError={error}
          door={door}
          comes={arrives}
          onSignedIn={() => void refresh()}
        />
      )}
      <Doorway door={gate ? door : "in"}>
        {inside && owner ? (
          <Inside auth={owner} refresh={refresh} leave={leave} client={client} onReady={onReady} />
        ) : gate ? null : (
          <Outside auth={auth} hash={hash} error={error} refresh={refresh} />
        )}
      </Doorway>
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

function Inside({
  auth,
  refresh,
  leave,
  client,
  onReady,
}: {
  auth: AuthState;
  refresh: () => Promise<void>;
  leave: () => Promise<void>;
  client: Client | null;
  onReady: () => void;
}) {
  const use = useMemo(() => ({ auth, refresh, leave }), [auth, refresh, leave]);
  if (!client) return <div className="page" />;
  return (
    <ClientContext.Provider value={client}>
      <AuthContext.Provider value={use}>
        <Signed onReady={onReady} />
      </AuthContext.Provider>
    </ClientContext.Provider>
  );
}

function Outside({
  auth,
  hash,
  error,
  refresh,
}: {
  auth: AuthState | null;
  hash: Hash;
  error: string;
  refresh: () => Promise<void>;
}) {
  const [codes, setCodes] = useState<string[]>();
  if (!auth) return <div className="page" />;
  const recover = sessionStorage.getItem("recover");
  if (recover && !auth.setup) {
    const done = () => {
      sessionStorage.removeItem("recover");
      void refresh();
    };
    return <RecoverScreen token={recover} onDone={done} />;
  }
  if (auth.needPasskey) return <PasskeyStep onDone={() => void refresh()} />;
  if (codes) return <RecoveryCodes codes={codes} onContinue={() => void refresh()} />;
  if (!hash.setup) return <NoOwnerScreen error={error} />;
  return (
    <WelcomeScreen
      auth={auth}
      setup={hash.setup}
      initialError={error}
      onClaimed={(made) => (made.length > 0 ? setCodes(made) : void refresh())}
      onSignedIn={() => void refresh()}
    />
  );
}

function Signed({ onReady }: { onReady: () => void }) {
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
  const ready = loaded && !!list;
  useEffect(() => {
    if (ready) onReady();
  }, [ready, onReady]);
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
