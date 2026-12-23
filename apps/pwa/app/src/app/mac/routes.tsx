import type { ReactNode } from "react";
import { ArtifactScreen } from "../../features/artifacts/index.ts";
import { ChatScreen } from "../../features/chat/index.ts";
import { ScreenPage } from "../../features/desktops/index.ts";
import { AllFilesScreen, FilePage } from "../../features/files/index.ts";
import { ChangePage } from "../../features/git/index.ts";
import { type Place as InboxPlace, InboxScreen } from "../../features/inbox/index.ts";
import { MachineEditorScreen } from "../../features/machines/index.ts";
import { ArchivedScreen, CoordinatorScreen } from "../../features/projects/index.ts";
import { AgendaScreen, SchedulesScreen } from "../../features/schedules/index.ts";
import { SettingsScreen } from "../../features/settings/index.ts";
import { NewThreadPage, ThreadScreen } from "../../features/thread/index.ts";
import { useView } from "../../hooks/useClient.ts";
import { isSettingsPath, match, pageUnderSettings } from "../../lib/router.ts";
import { editorPage } from "../editorPage.tsx";
import { gitRoute } from "../gitRoute.ts";
import { MachinesPage, machineItem, machinePlace, machinesHome } from "../MachinesPage.tsx";
import { Overview, overviewTabs } from "../Overview.tsx";

export interface MacPlace {
  main?: ReactNode;
  pane?: ReactNode;
  wide?: boolean;
  over?: ReactNode;
  project?: string;
  chat?: boolean;
  focus?: boolean;
  home?: string;
}

const chat = (project: string, pane?: ReactNode, wide?: boolean): MacPlace => ({
  main: <ChatScreen key={project} project={project} />,
  pane,
  wide,
  project,
  chat: true,
  home: `/p/${project}`,
});

const besideInbox = ({ project, thread, ...inbox }: InboxPlace) =>
  thread ? (
    <ThreadScreen key={thread} id={thread} inbox={inbox} />
  ) : (
    <ChatScreen key={project} project={project} inbox={inbox} />
  );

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
  const old =
    match("/p/:project/outputs", path) ??
    match("/p/:project/library", path) ??
    match("/p/:project/artifacts", path);
  return old ? `/p/${old.project}/files` : undefined;
}

export function useMacRoute(path: string, fallback?: string): MacPlace {
  const under = isSettingsPath(path) ? pageUnderSettings() : "";
  const place = usePage(under || path, fallback);
  return under ? { ...place, over: settingsOf(path) } : place;
}

function settingsOf(path: string): ReactNode {
  const m = match("/settings/:tab", path) ?? match("/settings/:tab/:id", path);
  return <SettingsScreen tab={m?.tab} />;
}

function usePage(path: string, fallback?: string): MacPlace {
  const g = gitRoute(path);
  const tid = g?.thread || (match("/t/:thread", path) ?? match("/t/:thread/editor", path))?.thread || "";
  const tproject = useView(tid ? [`thread:${tid}`] : [], (c) =>
    tid ? (c.core.thread(tid).thread?.project ?? "") : "",
  );
  if (g) {
    if (g.files)
      return {
        main: <ChangePage place={g.place} path={g.path} />,
        project: g.project || tproject,
        focus: true,
      };
    return chat(g.project || tproject, <ChangePage key={path} place={g.place} />, true);
  }
  if (tid && path.endsWith("/editor"))
    return {
      main: tproject ? editorPage(tproject, tid) : null,
      project: tproject ? tproject : fallback,
      focus: true,
    };
  if (tid) {
    const pane = <ThreadScreen key={tid} id={tid} />;
    return tproject ? chat(tproject, pane) : { pane, main: null };
  }
  const project = match("/p/:project", path)?.project ?? /^\/p\/([^/]+)\//.exec(path)?.[1];
  const inProject = project ? projectPage(path, decodeURIComponent(project)) : undefined;
  return inProject ?? machinePage(path, fallback) ?? topPage(path, fallback);
}

function projectPage(path: string, id: string): MacPlace | undefined {
  let m: Record<string, string> | null;
  if (match("/p/:project", path)) return chat(id);
  for (const tab of overviewTabs)
    if (match(`/p/:project/${tab}`, path)) return chat(id, <Overview key={id} project={id} tab={tab} />);
  if ((m = match("/p/:project/files/all", path) ?? match("/p/:project/files/all/:dir", path)))
    return chat(id, <AllFilesScreen key={m.dir ?? ""} project={id} dir={m.dir} />);
  if ((m = match("/p/:project/file/:path", path)))
    return chat(id, <FilePage key={m.path} project={id} path={m.path as string} />, true);
  if ((m = match("/p/:project/file/:path/full", path)))
    return { main: <FilePage key={m.path} project={id} path={m.path as string} />, project: id, focus: true };
  if ((m = match("/p/:project/artifacts/:name/full", path)))
    return {
      main: <ArtifactScreen key={`${id}/${m.name}`} project={id} name={m.name as string} />,
      project: id,
      focus: true,
    };
  if (match("/p/:project/threads/new", path)) return chat(id, <NewThreadPage key={id} project={id} />);
  if ((m = match("/p/:project/artifacts/:name", path)))
    return chat(id, <ArtifactScreen key={`${id}/${m.name}`} project={id} name={m.name as string} />, true);
  if (match("/p/:project/editor", path)) return { main: editorPage(id), project: id, focus: true };
  if ((m = match("/p/:project/schedules/:id", path)))
    return chat(id, <SchedulesScreen key={m.id} project={id} id={m.id} />);
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return chat(id, <SchedulesScreen key={m.run} project={id} id={m.id} run={m.run} />);
  if (match("/p/:project/coordinator", path)) return chat(id, <CoordinatorScreen project={id} />);
  return undefined;
}

function machinePage(path: string, project?: string): MacPlace | undefined {
  let m: Record<string, string> | null;
  if (
    (m =
      match("/machines/:id/desktops/:desktop", path) ??
      match("/machines/:id/desktops/:desktop/control", path))
  )
    return {
      main: (
        <ScreenPage
          key={m.desktop}
          machine={m.id as string}
          id={m.desktop as string}
          control={path.endsWith("/control")}
        />
      ),
      project,
      focus: true,
    };
  if ((m = match("/machines/:id/editor", path)))
    return { main: <MachineEditorScreen id={m.id as string} />, project, focus: true };
  const place = machinePlace(path);
  if (!place) return undefined;
  return {
    main: <MachinesPage {...place} />,
    pane: machineItem(place),
    project,
    home: machinesHome(place.tab),
  };
}

function topPage(path: string, project?: string): MacPlace {
  let m: Record<string, string> | null;
  if ((m = match("/inbox", path) ?? match("/inbox/:id", path)))
    return { main: <InboxScreen id={m.id} beside={besideInbox} />, project };
  if (path === "/schedules") return { main: <AgendaScreen />, project, home: "/schedules" };
  if ((m = match("/schedules/:project/:id", path) ?? match("/schedules/:project/:id/runs/:run", path)))
    return {
      main: <AgendaScreen on={m.id} />,
      pane: (
        <SchedulesScreen key={m.run ?? m.id} project={m.project as string} id={m.id} run={m.run} agenda />
      ),
      project,
      home: "/schedules",
    };
  if (path === "/archived") return { main: <ArchivedScreen />, project };
  if (path === "/library" && project)
    return chat(project, <Overview key={project} project={project} tab="files" />);
  const behind = project ? chat(project) : {};
  if (isSettingsPath(path)) return { ...behind, over: settingsOf(path) };
  return behind;
}
