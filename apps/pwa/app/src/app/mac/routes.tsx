import type { ReactNode } from "react";
import { ArtifactScreen, ArtifactsScreen } from "../../features/artifacts/index.ts";
import { ChatScreen } from "../../features/chat/index.ts";
import { ControlPage, DesktopPage, RemotePage } from "../../features/desktops/index.ts";
import { ChangePage, DiffWindow } from "../../features/git/index.ts";
import { InboxScreen } from "../../features/inbox/index.ts";
import { MachineEditorScreen } from "../../features/machines/index.ts";
import { ArchivedScreen, CoordinatorScreen } from "../../features/projects/index.ts";
import { AgendaScreen, SchedulesScreen } from "../../features/schedules/index.ts";
import { SettingsScreen } from "../../features/settings/index.ts";
import { NewThreadPage, ThreadScreen } from "../../features/thread/index.ts";
import { useView } from "../../hooks/useClient.ts";
import { isSettingsPath, match, pageUnderSettings } from "../../lib/router.ts";
import { editorPage } from "../editorPage.tsx";
import { gitRoute } from "../gitRoute.ts";
import { Overview, type OverviewTab } from "../Overview.tsx";
import { MachinesPage } from "./MachinesPage.tsx";

export interface MacPlace {
  /** The main column. */
  main?: ReactNode;
  /** The pane beside the chat. */
  pane?: ReactNode;
  /** A window over the app (Settings). */
  over?: ReactNode;
  /** The project the window shows. */
  project?: string;
  /** The main column is that project's chat. */
  chat?: boolean;
  /** The main column wants the width: the sidebar is a strip of its icons (the editor). */
  focus?: boolean;
}

const chat = (project: string, pane?: ReactNode): MacPlace => ({
  main: <ChatScreen key={project} project={project} />,
  pane,
  project,
  chat: true,
});

const overview = (project: string, tab: OverviewTab) =>
  chat(project, <Overview key={project} project={project} tab={tab} />);

/** An old address: Workers are Machines, and Credentials are Connections (connectors D22). */
// A credential's page was /credentials/<kind>:<name>; a connection's is its name.
const connectionKey = (rest: string) => rest.replace(/^\/connection(:|%3A)/i, "/");

export function movedTo(path: string): string | undefined {
  if (path === "/workers" || path.startsWith("/workers/")) return `/machines${path.slice(8)}`;
  if (path === "/connections" || path.startsWith("/connections/"))
    return `/machines/connections${path.slice(12)}`;
  if (path === "/credentials" || path.startsWith("/credentials/"))
    return `/machines/connections${connectionKey(path.slice(12))}`;
  if (path === "/machines/credentials" || path.startsWith("/machines/credentials/"))
    return `/machines/connections${connectionKey(path.slice(21))}`;
  if (path === "/settings/agents" || path.startsWith("/settings/agents/"))
    return `/machines/agents${path.slice(16)}`;
  return undefined;
}

/** Which page goes where in the wide window for an address. Settings opens over the page it was opened from, or
 * over the last project's chat when the app opened on it. */
export function useMacRoute(path: string, fallback?: string, start?: ReactNode): MacPlace {
  const under = isSettingsPath(path) ? pageUnderSettings() : "";
  const place = usePage(under || path, fallback, start);
  return under ? { ...place, over: settingsOf(path) } : place;
}

function settingsOf(path: string): ReactNode {
  const m = match("/settings/:tab", path) ?? match("/settings/:tab/:id", path);
  return <SettingsScreen tab={m?.tab} id={m?.id} />;
}

function usePage(path: string, fallback?: string, start?: ReactNode): MacPlace {
  let m: Record<string, string> | null;
  const g = gitRoute(path);
  // A thread's page opens beside its project's chat, once the thread says which project it is.
  const tid = g?.thread || (match("/t/:thread", path) ?? match("/t/:thread/editor", path))?.thread || "";
  const tproject = useView(tid ? [`thread:${tid}`] : [], (c) =>
    tid ? (c.core.thread(tid).thread?.project ?? "") : "",
  );
  if (g) {
    if (g.files)
      return {
        main: <DiffWindow place={g.place} path={g.path} />,
        project: g.project,
      };
    const project = g.project || tproject;
    return chat(project, <ChangePage key={path} place={g.place} pane />);
  }
  if ((m = match("/p/:project", path))) return chat(m.project as string);
  if ((m = match("/p/:project/threads", path))) return overview(m.project as string, "threads");
  if ((m = match("/p/:project/threads/new", path)))
    return chat(m.project as string, <NewThreadPage key={m.project} project={m.project as string} />);
  if ((m = match("/p/:project/files", path))) return overview(m.project as string, "files");
  if ((m = match("/p/:project/library", path))) return overview(m.project as string, "outputs");
  if ((m = match("/p/:project/artifacts", path)))
    return chat(m.project as string, <ArtifactsScreen key={m.project} project={m.project as string} />);
  if ((m = match("/p/:project/artifacts/:name", path)))
    return chat(
      m.project as string,
      <ArtifactScreen key={`${m.project}/${m.name}`} project={m.project as string} name={m.name as string} />,
    );
  if ((m = match("/p/:project/outputs", path))) return overview(m.project as string, "outputs");
  if ((m = match("/p/:project/editor", path)))
    return { main: editorPage(m.project as string), project: m.project, focus: true };
  if ((m = match("/p/:project/schedules", path))) return overview(m.project as string, "schedules");
  if ((m = match("/p/:project/schedules/:id", path)))
    return chat(m.project as string, <SchedulesScreen project={m.project as string} id={m.id} />);
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return chat(m.project as string, <SchedulesScreen project={m.project as string} id={m.id} run={m.run} />);
  if ((m = match("/p/:project/coordinator", path)))
    return chat(m.project as string, <CoordinatorScreen project={m.project as string} />);
  if ((m = match("/t/:thread", path))) {
    const id = m.thread as string;
    const project = tproject;
    const pane = <ThreadScreen key={id} id={id} />;
    return project ? chat(project, pane) : { pane, main: null };
  }
  if ((m = match("/t/:thread/editor", path)))
    return {
      main: tproject ? editorPage(tproject, m.thread) : null,
      project: tproject || fallback,
      focus: true,
    };
  if (match("/inbox", path)) return { main: <InboxScreen head={start} />, project: fallback };
  if ((m = match("/inbox/:id", path)))
    return { main: <InboxScreen id={m.id} head={start} />, project: fallback };
  if (path === "/schedules") return { main: <AgendaScreen />, project: fallback };
  if (path === "/archived") return { main: <ArchivedScreen />, project: fallback };
  if ((m = match("/machines/:id/desktops/:desktop", path)))
    return {
      main: <DesktopPage key={m.desktop} machine={m.id ?? ""} id={m.desktop ?? ""} />,
      project: fallback,
    };
  if ((m = match("/machines/:id/desktops/:desktop/control", path)))
    return {
      main: <ControlPage key={m.desktop} machine={m.id} desktop={m.desktop ?? ""} />,
      project: fallback,
    };
  if ((m = match("/machines/:id/remote", path)))
    return { main: <RemotePage key={m.id} machine={m.id ?? ""} />, project: fallback };
  if ((m = match("/machines/:id/editor", path)))
    return { main: <MachineEditorScreen id={m.id ?? ""} />, project: fallback };
  if (path === "/machines" || path.startsWith("/machines/"))
    return { main: <MachinesPage path={path} />, project: fallback };
  // The every-project Library left the address with the phone's tab bar: it is the last project's Outputs, as
  // Nav.select(.library(nil)) opens it.
  if (match("/library", path)) return fallback ? overview(fallback, "outputs") : {};
  const behind = fallback ? chat(fallback) : {};
  if (path === "/settings") return { ...behind, over: <SettingsScreen /> };
  if ((m = match("/settings/:tab", path))) return { ...behind, over: <SettingsScreen tab={m.tab} /> };
  if ((m = match("/settings/:tab/:id", path)))
    return { ...behind, over: <SettingsScreen tab={m.tab} id={m.id} /> };
  return behind;
}
