import { ArtifactScreen } from "../features/artifacts/index.ts";
import { ChatScreen } from "../features/chat/index.ts";
import { RemotePage, ScreenPage } from "../features/desktops/index.ts";
import { FilePage, FolderScreen } from "../features/files/index.ts";
import { GettingStarted } from "../features/getting-started/index.ts";
import { ChangePage } from "../features/git/index.ts";
import { InboxScreen } from "../features/inbox/index.ts";
import { MachineEditorScreen } from "../features/machines/index.ts";
import {
  ArchivedScreen,
  CoordinatorScreen,
  ProjectSearch,
  ProjectSettingsPage,
  ProjectsScreen,
} from "../features/projects/index.ts";
import { AgendaScreen, SchedulesScreen } from "../features/schedules/index.ts";
import { SettingsScreen } from "../features/settings/index.ts";
import { NewThreadPage, ThreadScreen } from "../features/thread/index.ts";
import { match } from "../lib/router.ts";
import { editorPage, ThreadEditor } from "./editorPage.tsx";
import { gitRoute } from "./gitRoute.ts";
import { MachinesPage, machineItem, machinePlace } from "./MachinesPage.tsx";
import { Overview, overviewTabs } from "./Overview.tsx";

export function phoneRoute(path: string, onNewProject: () => void) {
  let m: Record<string, string> | null;
  const g = gitRoute(path);
  if (g) return <ChangePage place={g.place} path={g.path} />;
  if ((m = match("/p/:project", path))) return <ChatScreen key={m.project} project={m.project as string} />;
  for (const tab of overviewTabs)
    if ((m = match(`/p/:project/${tab}`, path)))
      return <Overview key={m.project} project={m.project as string} tab={tab} />;
  if ((m = match("/p/:project/files/all", path)))
    return <Overview key={m.project} project={m.project as string} tab="files" />;
  if ((m = match("/p/:project/files/all/:dir", path)))
    return <FolderScreen key={m.dir} project={m.project as string} dir={m.dir as string} />;
  if ((m = match("/p/:project/file/:path", path) ?? match("/p/:project/file/:path/full", path)))
    return <FilePage key={m.path} project={m.project as string} path={m.path as string} />;
  if ((m = match("/p/:project/settings", path) ?? match("/p/:project/settings/:part", path)))
    return <ProjectSettingsPage key={m.part ?? ""} project={m.project as string} part={m.part} />;
  if ((m = match("/p/:project/coordinator", path)))
    return <CoordinatorScreen project={m.project as string} />;
  if ((m = match("/p/:project/artifacts/:name", path) ?? match("/p/:project/artifacts/:name/full", path)))
    return (
      <ArtifactScreen key={`${m.project}/${m.name}`} project={m.project as string} name={m.name as string} />
    );
  if ((m = match("/p/:project/threads/new", path)))
    return <NewThreadPage key={m.project} project={m.project as string} />;
  if ((m = match("/p/:project/schedules/:id", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} />;
  if ((m = match("/p/:project/schedules/:id/runs/:run", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} run={m.run} />;
  if ((m = match("/t/:thread", path))) return <ThreadScreen key={m.thread} id={m.thread as string} />;
  if ((m = match("/t/:thread/editor", path))) return <ThreadEditor key={m.thread} id={m.thread as string} />;
  if ((m = match("/p/:project/editor", path))) return editorPage(m.project as string);
  if ((m = match("/inbox", path))) return <InboxScreen />;
  if ((m = match("/inbox/:id", path))) return <InboxScreen id={m.id} />;
  if (path === "/schedules") return <AgendaScreen />;
  if ((m = match("/schedules/:project/:id", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} agenda />;
  if ((m = match("/schedules/:project/:id/runs/:run", path)))
    return <SchedulesScreen project={m.project as string} id={m.id} run={m.run} agenda />;
  if (path === "/archived") return <ArchivedScreen />;
  if (path === "/search") return <ProjectSearch />;
  if (
    (m =
      match("/machines/:id/desktops/:desktop", path) ??
      match("/machines/:id/desktops/:desktop/control", path))
  )
    return (
      <ScreenPage
        key={m.desktop}
        machine={m.id as string}
        id={m.desktop as string}
        control={path.endsWith("/control")}
      />
    );
  if ((m = match("/machines/:id/remote", path))) return <RemotePage key={m.id} machine={m.id as string} />;
  if ((m = match("/machines/:id/editor", path))) return <MachineEditorScreen id={m.id as string} />;
  const place = machinePlace(path);
  if (place) return machineItem(place) ?? <MachinesPage key="machines" {...place} />;
  if ((m = match("/settings", path))) return <SettingsScreen />;
  if ((m = match("/settings/:tab", path) ?? match("/settings/:tab/:id", path)))
    return <SettingsScreen tab={m.tab} />;
  return <ProjectsScreen onNewProject={onNewProject} head={<GettingStarted onNewProject={onNewProject} />} />;
}
