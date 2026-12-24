import AppRules
import DesignSystem
import SwiftUI

struct RouteView: View {
    @Environment(Nav.self) private var nav
    let route: Route

    var body: some View {
        #if os(iOS)
            screen
                .zoomed(from: nav.zooms[route])
                .modifier(TabBarShown())
                .modifier(EdgeSwipe(on: !nav.driving))
        #else
            screen
        #endif
    }

    @ViewBuilder private var screen: some View {
        switch route {
        case .chat(let p): ChatScreen(project: p)
        case .overview(let p): OverviewScreen(project: p)
        case .project(let p): ProjectSettingsPage(project: p)
        case .projectMachines(let p): ProjectMachinesPage(project: p)
        case .runsOn(let p): RunsOnPage(project: p)
        case .archived: ArchivedScreen()
        case .thread(let id): ThreadScreen(id: id)
        case .newThread(let p): NewThreadPage(project: p)
        case .change(let t): ChangePage(target: t)
        case .files(let p, let folder): AllFilesPage(project: p, folder: folder)
        case .file(let spot): FilePage(spot: spot).id(spot.path)
        case .artifact(let p, let name): ArtifactPage(project: p, name: name).id("\(p)/\(name)")
        case .schedule(let p, let id): SchedulePage(project: p, id: id)
        case .scheduleRun(let p, let id, let run): RunPage(project: p, schedule: id, run: run)
        case .inbox, .inboxItem: InboxScreen()
        case .agenda: AgendaScreen()
        case .machines, .agents: MachinesScreen()
        case .machine(let id): MachinePage(id: id)
        case .machineAgents(let id): MachinePage(id: id, part: .agents)
        case .machineProjects(let id): MachinePage(id: id, part: .projects)
        case .machineDetails(let id): MachinePage(id: id, part: .details)
        case .desktop(let id): ScreenPage(desktop: id)
        case .harness(let id): AgentPage(id: id)
        case .credentials: ConnectionsPage()
        case .credential(let key): ConnectionPage(key: key)
        case .settings, .search: EmptyView()
        }
    }
}
