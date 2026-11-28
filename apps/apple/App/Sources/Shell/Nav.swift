import ClientKit
import CoreFFI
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
    case takeover(String)
    case inbox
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

/// iPhone: four tabs, one per kind of thing.
enum PhoneTab: Hashable {
    case projects, inbox, schedules, machines
}

/// The pages the project panel pushes over its threads.
enum PanelPage: Hashable {
    case files
    case folder(String)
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
    /// Sheets: the account (from the avatar), a project's panel, an approval, a new schedule.
    var account = false
    var panel: String?
    var panelPath: [PanelPage] = []
    /// iPhone: a project's Settings, its own sheet from the chat's title capsule.
    var projectSettings: String?
    var approval: String?
    /// iPhone: the thread open as a sheet over the page you were on, what it pushed (its plan, Take Over), and the
    /// thread whose screen floats over the app in picture in picture.
    var threadSheet: String?
    var threadPath: [Route] = []
    /// iPhone: the thread a New Thread sheet starts from, shown over the thread's sheet.
    var newThreadFrom: String?
    var pip: String?
    var newSchedule = false
    var newScheduleProject = ""
    var inspector = true
    var focusComposer = 0
    /// The question the composer answers in your own words, and the words it sent.
    var answering: QuestionVm?
    var answered: OwnAnswer?
    var newProject = false
    var compact = false
    var lastProject: String?

    func select(_ r: Route) {
        if compact {
            switch r {
            case .inbox: tab = .inbox; inboxPath = []
            case .approval(let id): approval = id
            case .library(let p):
                if let p { openPanel(p, .files) } else { tab = .projects; projectsPath = [] }
            case .threads(let p): openPanel(p, nil)
            case .search: tab = .projects; projectsPath = []; searching = true
            case .settings: account = true
            case .machines: tab = .machines; machinesPath = []
            case .agents, .credentials, .machine, .agent, .harness, .credential: tab = .machines; machinesPath = [r]
            case .schedules: tab = .schedules; schedulesPath = []
            case .allSchedules, .schedule, .scheduleRun: tab = .schedules; schedulesPath = [r]
            case .thread(let id): openThread(id)
            default: tab = .projects; projectsPath = [r]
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
            case .threads(let p): openPanel(p, nil)
            case .library(let p): if let p { openPanel(p, .files) } else { select(r) }
            case .settings, .search, .inbox, .machines, .schedules: select(r)
            case .thread(let id): openThread(id)
            case .takeover, .control:
                if threadSheet != nil { threadPath.append(r) } else { push(r) }
            default:
                push(r)
            }
            return
        }
        switch r {
        case .inbox, .machines, .agents, .credentials, .settings, .search, .chat, .threads, .schedules, .allSchedules, .library:
            select(r)
        case .approval:
            if section != .inbox { section = .inbox }
            path = [r]
        default:
            path.append(r)
        }
    }

    /// iPhone: pushes on the current tab, closing any sheet over it.
    private func push(_ r: Route) {
        if panel != nil { panel = nil }
        if approval != nil { approval = nil }
        if threadSheet != nil { threadSheet = nil }
        switch tab {
        case .projects: projectsPath.append(r)
        case .inbox: inboxPath.append(r)
        case .schedules: schedulesPath.append(r)
        case .machines: machinesPath.append(r)
        }
    }

    /// iPhone: a thread opens as a sheet over the page you are on. From the panel or an approval, that sheet closes
    /// first and the thread's opens once it is gone.
    func openThread(_ id: String) {
        threadPath = []
        if compact { inspector = false }
        if pip == id { pip = nil }
        guard panel != nil || approval != nil || account else {
            threadSheet = id
            return
        }
        panel = nil
        approval = nil
        account = false
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(450))
            threadSheet = id
        }
    }

    /// The project's panel on its threads, or with Files or Settings pushed.
    func openPanel(_ project: String, _ page: PanelPage?) {
        panelPath = page.map { [$0] } ?? []
        panel = project
    }

    func goChat() {
        if let p = lastProject { select(.chat(p)) }
    }

    func back() {
        if compact, threadSheet != nil, !threadPath.isEmpty {
            _ = threadPath.popLast()
            return
        }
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
    let route: Route

    var body: some View {
        #if os(iOS)
        screen.toolbar(fullScreen ? .hidden : .automatic, for: .tabBar)
        #else
        screen
        #endif
    }

    /// Chat, thread and take-over screens own the whole iPhone screen, as on the boards.
    private var fullScreen: Bool {
        switch route {
        case .chat, .thread, .takeover, .control, .approval: true
        default: false
        }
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
        case .thread(let id): ThreadScreen(id: id)
        case .takeover(let id): TakeoverScreen(id: id)
        case .inbox: InboxScreen()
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
