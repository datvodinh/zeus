import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

extension EnvironmentValues {
    /// iPhone: the tab whose stack a screen is in.
    @Entry var phoneTab: PhoneTab?
}

/// Words typed in the composer to answer a question.
struct OwnAnswer: Equatable {
    let id: String
    let text: String
    let nonce = UUID()
}

@MainActor
@Observable
final class Nav {
    /// iPhone: one stack per tab, and what opens as a sheet over it.
    var tab: PhoneTab = .projects
    var projectsPath: [Route] = []
    var inboxPath: [Route] = []
    var schedulesPath: [Route] = []
    var machinesPath: [Route] = []
    /// The one search, on Projects.
    var query = ""
    var searching = false
    /// The search's project token (from Files); backspacing it searches every project.
    var searchProject: String?
    /// Sheets: the account (from the avatar), an approval, a new schedule.
    var account = false
    /// iPhone: the tab the next Overview opens on. The desk's Overview stays open in the pane, so it also takes the
    /// tab each time `overviewAsks` moves.
    var overviewTab = OverviewTab.threads
    var overviewAsks = 0
    /// iPhone: a project's Settings, its own sheet from the chat's title capsule.
    var projectSettings: String?
    /// The Mac: the project whose Coordinator page is open as a sheet, from the Project Settings popover.
    var coordinatorPage: String?
    var approval: String?
    /// iPhone: the thread a New Thread sheet starts from, shown over the thread's page.
    var newThreadFrom: String?
    /// The thread whose screen floats over the app in picture in picture.
    var pip: String?
    /// The thread whose live frame is open over its feed. Here, not in the thread page, so Escape reaches it.
    var frame: String?
    /// The desk: the artifact filling the window, at the version the pane showed. Here, so Escape reaches it.
    var fill: ArtifactVm?
    /// A message search found, which its chat scrolls to and marks.
    var found: FoundMessage?
    /// The message in a thread that a "From" or "Sent to" line of the chat opened it on.
    var target: ThreadTarget?
    /// iPhone: the thread an Overview row opened, so its page zooms out of that row.
    var zoomThread: String?
    var newSchedule = false
    var newScheduleProject = ""
    var inspector = true
    var focusComposer = 0
    /// The question the composer answers in your own words, and the words it sent.
    var answering: QuestionVm?
    var answered: OwnAnswer?
    var newProject = false
    /// The desk (the Mac, an iPad in a regular width) lays the iPhone's stacks side by side: `tab` is the main column,
    /// `projectsPath` the pane beside the chat with the Overview at its root, `pane` whether it is open. `lay` moves
    /// between the two layouts.
    private(set) var desk = Nav.onMac
    var pane = false
    var lastProject: String?
    /// The Archived list, as a sheet over the app.
    var archived = false
    /// Mac: counts presses of the toolbar's plus while the pane shows the Overview, which acts on its open tab.
    var overviewPlus = 0

    /// The tab and its stacks as one value, so the rules in `Stacks` move them. Writes only what changed, and views
    /// read the stored stacks, so a view watching one stack is not redrawn when another moves.
    private var stacks: Stacks {
        get { Stacks(tab: tab, projects: projectsPath, inbox: inboxPath, schedules: schedulesPath, machines: machinesPath) }
        set {
            if tab != newValue.tab { tab = newValue.tab }
            if projectsPath != newValue.projects { projectsPath = newValue.projects }
            if inboxPath != newValue.inbox { inboxPath = newValue.inbox }
            if schedulesPath != newValue.schedules { schedulesPath = newValue.schedules }
            if machinesPath != newValue.machines { machinesPath = newValue.machines }
        }
    }

    private static let onMac: Bool = {
        #if os(macOS)
            true
        #else
            false
        #endif
    }()

    func select(_ r: Route) {
        switch r {
        case .inbox: stacks.select(.inbox)
        case .inboxItem: stacks.select(.inbox, [r])
        case .approval(let id): approval = id
        case .library(let p):
            if let p {
                openOverview(p, .files)
            } else {
                stacks.select(.projects)
            }
        case .threads(let p): openOverview(p, .threads)
        case .search where desk: searching = true
        case .search:
            stacks.select(.projects)
            searching = true
        case .chat(let p) where desk:
            tab = .projects
            if lastProject != p { projectsPath = [] }
            lastProject = p
            if let found, !found.kept(opening: p) { self.found = nil }
        case .settings: account = true
        case .machines: stacks.select(.machines)
        case .agents, .credentials, .machine, .agent, .harness, .credential: stacks.select(.machines, [r])
        case .schedules: stacks.select(.schedules)
        case .allSchedules, .schedule, .scheduleRun: stacks.select(.schedules, [r])
        case .thread(let id): openThread(id)
        default:
            stacks.select(.projects, [r])
            pane = desk
        }
    }

    /// Opens a screen on top of the current one (a thread from the chat, an approval from a thread).
    func open(_ r: Route) {
        switch r {
        case .approval(let id): approval = id
        case .threads(let p): openOverview(p, .threads)
        case .library(let p): if let p { openOverview(p, .files) } else { select(r) }
        case .settings, .search, .inbox, .machines, .schedules: select(r)
        case .chat where desk: select(r)
        case .thread(let id): openThread(id)
        default:
            push(r)
        }
    }

    /// iPhone: pushes on the current tab, closing any sheet over it.
    private func push(_ r: Route) {
        if approval != nil { approval = nil }
        if account { account = false }
        if r != .thread(zoomThread ?? "") { zoomThread = nil }
        if desk, tab == .projects { pane = true }
        stacks.push(r)
    }

    /// iPhone: a thread is a pushed page on the tab you are on (design system 51). The page already on top stays.
    func openThread(_ id: String) {
        inspector = false
        if let target, !target.kept(opening: id) { self.target = nil }
        if pip == id { pip = nil }
        guard !top(.thread(id)) else { return }
        push(.thread(id))
    }

    /// A thread opened on one of its messages (a line of the chat).
    func openThread(_ id: String, at target: ThreadTarget) {
        self.target = target
        openThread(id)
    }

    /// iPhone: a project's Overview, pushed from the chat's threads button, on the tab asked for.
    func openOverview(_ project: String, _ tab: OverviewTab) {
        overviewTab = tab
        if desk {
            showPane(project)
            overviewAsks += 1
            return
        }
        guard !top(.overview(project)) else { return }
        push(.overview(project))
    }

    /// iPhone: back to the project's chat when it is under the current page, else the chat pushed fresh.
    func returnToChat(_ project: String) {
        if stacks.returnTo(.chat(project)) { return }
        open(.chat(project))
    }

    /// Back to a thread's page when it is under the current page, else the page pushed fresh.
    func returnToThread(_ id: String) {
        if stacks.returnTo(.thread(id)) { return }
        open(.thread(id))
    }

    /// iPhone: swaps the page on top of the current tab for another (a New thread page for its thread).
    func replaceTop(with r: Route) {
        guard stacks.replaceTop(with: r) else {
            open(r)
            return
        }
    }

    /// iPhone: whether this page is the one on top of the current tab.
    func top(_ r: Route) -> Bool { current.last == r }

    /// iPhone: a tab's stack.
    func stack(_ t: PhoneTab) -> [Route] {
        switch t {
        case .projects: projectsPath
        case .inbox: inboxPath
        case .schedules: schedulesPath
        case .machines: machinesPath
        }
    }

    /// iPhone: whether a tab's bar is hidden, read by every screen in its stack from this one state, so the bar comes
    /// back as the pop starts rather than after the page has gone.
    func barHidden(_ t: PhoneTab) -> Bool { Stacks.barHidden(stack(t)) }

    /// iPhone: the current tab's stack.
    var current: [Route] { stack(tab) }

    /// Mac: the pane on a project's Overview, beside that project's chat.
    func showPane(_ project: String) {
        tab = .projects
        lastProject = project
        projectsPath = []
        pane = true
    }

    /// Mac: a thread in the pane, beside its own project's chat (from search, a notification or the menu bar).
    func showThread(_ project: String, _ id: String) {
        showPane(project)
        projectsPath = [.thread(id)]
    }

    /// The chat's threads button: the Overview, pushed on iPhone; on the Mac it opens and closes the pane.
    func threads(_ project: String) {
        if desk, pane { closePane() } else { openOverview(project, .threads) }
    }

    /// Mac: the threads button and Escape. Closing leaves the Overview for the next time.
    func closePane() {
        pane = false
        projectsPath = []
        frame = nil
        fill = nil
    }

    /// What the desk's Escape closes next: the palette, then the live frame, then the pane.
    func escapes(paneShown: Bool) -> EscapeStep {
        let filled = fill.map { Route.artifact($0.project, $0.name) }
        return EscapeStep.next(searching: searching, filled: filled, frame: frame, pane: paneShown, pages: projectsPath)
    }

    func escape(paneShown: Bool) {
        switch escapes(paneShown: paneShown) {
        case .palette:
            searching = false
            query = ""
        case .fill: fill = nil
        case .frame: frame = nil
        case .pane: closePane()
        case .nothing: break
        }
    }

    /// A message from search: its project's chat, which scrolls to it.
    func reveal(_ project: String, message: String) {
        select(.chat(project))
        found = FoundMessage(project: project, message: message)
    }

    /// A project was deleted: every page of it closes to Projects. `gone` says a thread's page is of it (the core let
    /// go of the thread).
    func forget(_ project: String, gone: @escaping (String) -> Bool) {
        let of: (Route) -> Bool = { r in
            switch r {
            case .chat(let p), .threads(let p), .schedules(let p), .overview(let p), .newThread(let p), .files(let p, _),
                .schedule(let p, _), .scheduleRun(let p, _, _), .library(.some(let p)), .artifacts(let p), .artifact(let p, _):
                p == project
            case .thread(let id): gone(id)
            default: false
            }
        }
        if lastProject == project { lastProject = nil }
        if fill?.project == project { fill = nil }
        if projectsPath.contains(where: of) { projectsPath = [] }
        if projectSettings == project { projectSettings = nil }
    }

    func back() { stacks.back() }

    /// An iPad that changes width moves between the iPhone's tabs and the desk. The other tabs' stacks mean the same
    /// on both; the Projects stack becomes the chat and the pane, or back, keeping the page on top (`DeskPane`).
    func lay(_ layout: AppLayout) {
        let on = layout == .desk
        guard on != desk else { return }
        if on {
            let moved = DeskPane(phone: projectsPath)
            if let p = moved.project { lastProject = p }
            projectsPath = moved.pages
            // The phone keeps the pane closed, so this only adds to what the window restored at launch.
            if moved.open { pane = true }
        } else {
            projectsPath = DeskPane(project: lastProject, open: pane, pages: projectsPath).phone
            pane = false
        }
        desk = on
    }

    /// The Go menu's Command 1 to 4: the open project's chat, or its Overview on that tab.
    func go(_ page: GoPage) {
        guard let p = lastProject else { return }
        if let t = page.overview { openOverview(p, t) } else { select(.chat(p)) }
    }
}

/// The view for a pushed route.
struct RouteView: View {
    @Environment(Nav.self) private var nav
    let route: Route

    var body: some View {
        #if os(iOS)
            screen.modifier(TabBarShown()).modifier(EdgeSwipe(on: !route.drivesScreen))
        #else
            screen
        #endif
    }

    @ViewBuilder private var screen: some View {
        switch route {
        case .chat(let p): ChatScreen(project: p).modifier(ZoomDestination(id: p))
        case .threads(let p): ThreadsScreen(project: p)
        case .schedules(let p): SchedulesScreen(project: p)
        case .allSchedules: AllSchedulesScreen()
        case .schedule(let p, let id): ScheduleDetailScreen(project: p, id: id)
        case .scheduleRun(let p, let id, let run): ScheduleRunScreen(project: p, schedule: id, run: run)
        case .library(let p): LibraryScreen(project: p)
        case .call(let thread, let call): CallScreen(thread: thread, call: call)
        case .thread(let id): ThreadScreen(id: id).fileHost().modifier(ZoomDestination(id: "thread-\(id)", on: nav.zoomThread == id))
        case .change(let t): ChangeScreen(target: t)
        case .changedFile(let t, let path): DiffPage(target: t, path: path)
        case .newThread(let p): NewThreadPage(project: p)
        case .overview(let p): OverviewScreen(project: p).fileHost()
        case .files(let p, let path): FolderPage(project: p, path: path).fileHost()
        case .artifacts(let p): ArtifactsScreen(project: p)
        case .artifact(let p, let name): ArtifactScreen(project: p, name: name).id("\(p)/\(name)")
        case .inbox: InboxScreen()
        case .inboxItem(let id): InboxItemScreen(id: id)
        case .approval(let id): ApprovalScreen(id: id)
        case .machines: MachinesScreen()
        case .machine(let id): MachineDetailScreen(id: id)
        case .machineDetails(let id): MachineDetailScreen(id: id, details: true)
        case .machineThreads(let id): MachineThreadsScreen(machine: id)
        case .desktops(let id): DesktopsScreen(machine: id)
        case .desktop(let id): DesktopScreen(id: id)
        case .control(let id): ControlScreen(desktop: id)
        case .agents: AgentsScreen()
        case .agent(let id): AgentDetailScreen(id: id)
        case .harness(let h): HarnessScreen(harness: h)
        case .credentials: ConnectionsScreen()
        case .credential(let key): ConnectionDetailScreen(key: key)
        case .settings: SettingsScreen()
        case .search: SearchScreen()
        }
    }
}
