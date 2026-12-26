import { ArtifactScreen, ArtifactsScreen } from "../features/artifacts/index.ts";
import { ChatScreen } from "../features/chat/index.ts";
import { ConnectionsScreen } from "../features/connections/index.ts";
import { ControlPage, DesktopGrid, DesktopPage, RemotePage } from "../features/desktops/index.ts";
import { GettingStarted } from "../features/getting-started/index.ts";
import { ChangePage, DiffPage } from "../features/git/index.ts";
import { InboxScreen } from "../features/inbox/index.ts";
import { MachineEditorScreen, MachinesScreen } from "../features/machines/index.ts";
import { ArchivedScreen, CoordinatorScreen, ProjectsScreen } from "../features/projects/index.ts";
import { AgendaScreen, SchedulesScreen } from "../features/schedules/index.ts";
import { AgentsScreen, SettingsScreen } from "../features/settings/index.ts";
import { NewThreadPage, ThreadScreen } from "../features/thread/index.ts";
import { match } from "../lib/router.ts";
import { editorPage, ThreadEditor } from "./editorPage.tsx";
import { gitRoute } from "./gitRoute.ts";
import { Overview, type OverviewTab } from "./Overview.tsx";

/** The phone's pages (the iPhone layout under 700 wide). */
export function phoneRoute(path: string, onNewProject: () => void) {
  let m: Record<string, string> | null;
  const g = gitRoute(path);
  if (g) return g.path ? <DiffPage place={g.place} path={g.path} /> : <ChangePage place={g.place} />;
  if ((m = match("/p/:project", path))) return <ChatScreen key={m.project} project={m.project as string} />;
  const ov = overviewOf(path);
  if (ov) return <Overview key={ov.project} project={ov.project} tab={ov.tab} />;
  if ((m = match("/p/:project/coordinator", path)))
    return <CoordinatorScreen project={m.project as string} />;
  if ((m = match("/p/:project/artifacts", path)))
    return <ArtifactsScreen key={m.project} project={m.project as string} />;
  if ((m = match("/p/:project/artifacts/:name", path)))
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
  if (path === "/archived") return <ArchivedScreen />;
  if ((m = match("/machines", path))) return <MachinesScreen />;
  if ((m = match("/machines/new", path))) return <MachinesScreen key="new" adding />;
  if ((m = match("/machines/agents", path))) return <AgentsScreen />;
  if ((m = match("/machines/agents/:id", path))) return <AgentsScreen id={m.id} />;
  if ((m = match("/machines/connections", path))) return <ConnectionsScreen />;
  if ((m = match("/machines/connections/:name", path))) return <ConnectionsScreen sel={m.name} />;
  if ((m = match("/machines/:id", path)))
    return <MachinesScreen id={m.id} screens={(x) => <DesktopGrid m={x} />} />;
  if ((m = match("/machines/:id/desktops/:desktop", path)))
    return <DesktopPage key={m.desktop} machine={m.id ?? ""} id={m.desktop ?? ""} />;
  if ((m = match("/machines/:id/desktops/:desktop/control", path)))
    return <ControlPage key={m.desktop} machine={m.id} desktop={m.desktop ?? ""} />;
  if ((m = match("/machines/:id/remote", path))) return <RemotePage key={m.id} machine={m.id ?? ""} />;
  if ((m = match("/machines/:id/editor", path))) return <MachineEditorScreen id={m.id ?? ""} />;
  if ((m = match("/settings", path))) return <SettingsScreen />;
  if ((m = match("/settings/:tab", path))) return <SettingsScreen tab={m.tab} />;
  if ((m = match("/settings/:tab/:id", path))) return <SettingsScreen tab={m.tab} id={m.id} />;
  return (
    <ProjectsScreen
      onNewProject={onNewProject}
      head={<GettingStarted onNewProject={onNewProject} />}
      search={path === "/search"}
    />
  );
}

/** The Overview's tab an address names; a project's old Library address opens Outputs, as wide. */
function overviewOf(path: string): { project: string; tab: OverviewTab } | undefined {
  for (const sub of ["threads", "schedules", "outputs", "files", "library"] as const) {
    const project = match(`/p/:project/${sub}`, path)?.project;
    if (project) return { project, tab: sub === "library" ? "outputs" : sub };
  }
  return undefined;
}
