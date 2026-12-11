import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// A place in the app. Sidebar sections on the Mac and iPad; pushed screens everywhere.
enum Route: Hashable, Codable {
    case chat(String)
    case threads(String)
    case schedules(String)
    case allSchedules
    case schedule(String, String)
    case scheduleRun(String, String, String)
    case library(String?)
    case thread(String)
    case change(ChangeTarget)
    case changedFile(ChangeTarget, String)
    case overview(String)
    case files(String, String)
    case newThread(String)
    case takeover(String)
    case inbox
    case inboxItem(String)
    case approval(String)
    case machines
    case machine(String)
    case machineDetails(String)
    case machineThreads(String)
    case desktops(String)
    case desktop(String)
    case control(String)
    case agents
    case agent(String)
    case harness(String)
    case credentials
    case credential(String)
    case settings
    case search
}

extension Route {
    /// iPhone: chat, Overview, thread and take-over pages own the whole screen, as on the boards; the tab bar hides
    /// while one is anywhere in the tab's stack, so a page pushed over one keeps it hidden.
    var ownsScreen: Bool {
        switch self {
        case .chat, .thread, .change, .changedFile, .overview, .newThread, .takeover, .control, .approval, .inboxItem: true
        default: false
        }
    }

    /// The control page, where you drive a remote screen.
    var drivesScreen: Bool {
        switch self {
        case .takeover, .control: true
        default: false
        }
    }
}

/// iPhone: four tabs, one per kind of thing.
enum PhoneTab: Hashable {
    case projects, inbox, schedules, machines
}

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
    /// Mac and iPad: the sidebar section, and what's pushed on it.
    var section: Route?
    var path: [Route] = []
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
    /// iPhone: the tab the next Overview opens on.
    var overviewTab = OverviewTab.threads
    /// iPhone: a project's Settings, its own sheet from the chat's title capsule.
    var projectSettings: String?
    var approval: String?
    /// iPhone: the thread a New Thread sheet starts from, shown over the thread's page.
    var newThreadFrom: String?
    /// The thread whose screen floats over the app in picture in picture.
    var pip: String?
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
    /// The Mac's one window lays the iPhone's stacks side by side (mac-spec v1.0): `tab` is the main column (the open
    /// project's chat, Inbox, Schedules or Machines), `projectsPath` is the pane beside the chat with the project's
    /// Overview at its root, and `pane` says whether it is open.
    let desk = Nav.onMac
    var compact = Nav.onMac
    var pane = false
    var lastProject: String?
    /// The Archived list, as a sheet over the app.
    var archived = false
    /// Mac: counts presses of the toolbar's plus while the pane shows the Overview, which acts on its open tab.
    var overviewPlus = 0

    private static let onMac: Bool = {
        #if os(macOS)
            true
        #else
            false
        #endif
    }()

    func select(_ r: Route) {
        if compact {
            switch r {
            case .inbox:
                tab = .inbox
                inboxPath = []
            case .inboxItem:
                tab = .inbox
                inboxPath = [r]
            case .approval(let id): approval = id
            case .library(let p):
                if let p {
                    openOverview(p, .files)
                } else {
                    tab = .projects
                    projectsPath = []
                }
            case .threads(let p): openOverview(p, .threads)
            case .search where desk: searching = true
            case .search:
                tab = .projects
                projectsPath = []
                searching = true
            case .chat(let p) where desk:
                tab = .projects
                if lastProject != p { projectsPath = [] }
                lastProject = p
            case .settings: account = true
            case .machines:
                tab = .machines
                machinesPath = []
            case .agents, .credentials, .machine, .agent, .harness, .credential:
                tab = .machines
                machinesPath = [r]
            case .schedules:
                tab = .schedules
                schedulesPath = []
            case .allSchedules, .schedule, .scheduleRun:
                tab = .schedules
                schedulesPath = [r]
            case .thread(let id): openThread(id)
            default:
                tab = .projects
                projectsPath = [r]
                pane = desk
            }
            return
        }
        section = r
        path = []
        switch r {
        case .chat(let p), .threads(let p), .schedules(let p), .library(.some(let p)): lastProject = p
        default: break
        }
    }

    /// Opens a screen on top of the current one (a thread from the chat, an approval from a thread).
    func open(_ r: Route) {
        if compact {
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
            return
        }
        switch r {
        case .inbox, .machines, .agents, .credentials, .settings, .search, .chat, .threads, .schedules, .allSchedules, .library:
            select(r)
        case .approval, .inboxItem:
            if section != .inbox { section = .inbox }
            path = [r]
        default:
            path.append(r)
        }
    }

    /// iPhone: pushes on the current tab, closing any sheet over it.
    private func push(_ r: Route) {
        if approval != nil { approval = nil }
        if account { account = false }
        if r != .thread(zoomThread ?? "") { zoomThread = nil }
        if desk, tab == .projects { pane = true }
        switch tab {
        case .projects: projectsPath.append(r)
        case .inbox: inboxPath.append(r)
        case .schedules: schedulesPath.append(r)
        case .machines: machinesPath.append(r)
        }
    }

    /// iPhone: a thread is a pushed page on the tab you are on (design system 51). The page already on top stays.
    func openThread(_ id: String) {
        if compact { inspector = false }
        if pip == id { pip = nil }
        guard !top(.thread(id)) else { return }
        push(.thread(id))
    }

    /// iPhone: a project's Overview, pushed from the chat's threads button, on the tab asked for.
    func openOverview(_ project: String, _ tab: OverviewTab) {
        overviewTab = tab
        if desk {
            showPane(project)
            return
        }
        guard !top(.overview(project)) else { return }
        push(.overview(project))
    }

    /// iPhone: back to the project's chat when it is under the current page, else the chat pushed fresh.
    func returnToChat(_ project: String) {
        if compact, let i = current.lastIndex(of: .chat(project)) {
            current = Array(current.prefix(i + 1))
        } else {
            open(.chat(project))
        }
    }

    /// Back to a thread's page when it is under the current page, else the page pushed fresh.
    func returnToThread(_ id: String) {
        if compact, let i = current.lastIndex(of: .thread(id)) {
            current = Array(current.prefix(i + 1))
        } else if !compact, let i = path.lastIndex(of: .thread(id)) {
            path = Array(path.prefix(i + 1))
        } else {
            open(.thread(id))
        }
    }

    /// iPhone: swaps the page on top of the current tab for another (a New thread page for its thread).
    func replaceTop(with r: Route) {
        guard compact, !current.isEmpty else {
            open(r)
            return
        }
        current[current.count - 1] = r
    }

    /// iPhone: whether this page is the one on top of the current tab.
    func top(_ r: Route) -> Bool { compact && current.last == r }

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
    func barHidden(_ t: PhoneTab) -> Bool { stack(t).contains(where: \.ownsScreen) }

    /// iPhone: the current tab's stack.
    var current: [Route] {
        get {
            switch tab {
            case .projects: projectsPath
            case .inbox: inboxPath
            case .schedules: schedulesPath
            case .machines: machinesPath
            }
        }
        set {
            switch tab {
            case .projects: projectsPath = newValue
            case .inbox: inboxPath = newValue
            case .schedules: schedulesPath = newValue
            case .machines: machinesPath = newValue
            }
        }
    }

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
    }

    /// A project was deleted: every page of it closes to Projects. `gone` says a thread's page is of it (the core let
    /// go of the thread).
    func forget(_ project: String, gone: (String) -> Bool) {
        let of: (Route) -> Bool = { r in
            switch r {
            case .chat(let p), .threads(let p), .schedules(let p), .overview(let p), .newThread(let p), .files(let p, _),
                .schedule(let p, _), .scheduleRun(let p, _, _), .library(.some(let p)):
                p == project
            case .thread(let id), .takeover(let id): gone(id)
            default: false
            }
        }
        if lastProject == project { lastProject = nil }
        if let s = section, of(s) {
            section = nil
            path = []
        }
        path.removeAll(where: of)
        if projectsPath.contains(where: of) { projectsPath = [] }
        if projectSettings == project { projectSettings = nil }
    }

    func back() {
        if compact {
            switch tab {
            case .projects: _ = projectsPath.popLast()
            case .inbox: _ = inboxPath.popLast()
            case .schedules: _ = schedulesPath.popLast()
            case .machines: _ = machinesPath.popLast()
            }
        } else {
            _ = path.popLast()
        }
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
        case .thread(let id): ThreadScreen(id: id).fileHost().modifier(ZoomDestination(id: "thread-\(id)", on: nav.zoomThread == id))
        case .change(let t): ChangeScreen(target: t)
        case .changedFile(let t, let path): DiffPage(target: t, path: path)
        case .newThread(let p): NewThreadPage(project: p)
        case .overview(let p): OverviewScreen(project: p).fileHost()
        case .files(let p, let path): FolderPage(project: p, path: path).fileHost()
        case .takeover(let id): TakeoverScreen(id: id)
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
        case .credentials: CredentialsScreen()
        case .credential(let key): CredentialDetailScreen(key: key)
        case .settings: SettingsScreen()
        case .search: SearchScreen()
        }
    }
}
