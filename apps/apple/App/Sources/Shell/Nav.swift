import ClientKit
import Observation
import SwiftUI

/// A place in the app. Sidebar sections on the Mac and iPad; pushed screens everywhere.
enum Route: Hashable, Codable {
    case chat(String)
    case threads(String)
    case schedules(String)
    case schedule(String, String)
    case scheduleRun(String, String, String)
    case library(String?)
    case thread(String)
    case takeover(String)
    case inbox
    case approval(String)
    case machines
    case machine(String)
    case agents
    case agent(String)
    case credentials
    case credential(String)
    case settings
    case search
}

/// iPhone: four tabs, one per kind of thing.
enum PhoneTab: Hashable {
    case projects, inbox, schedules, machines
}

/// The Machines tab's three views.
enum MachinesView: String, CaseIterable, CustomStringConvertible {
    case machines = "Machines", agents = "Agents", credentials = "Credentials"
    var description: String { rawValue }
}

/// The project panel's three pages.
enum PanelPage: String, CaseIterable, CustomStringConvertible {
    case threads = "Threads", files = "Files", settings = "Settings"
    var description: String { rawValue }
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
    var machinesView = MachinesView.machines
    /// The one search, on Projects.
    var query = ""
    var searching = false
    /// Sheets: the account (from the avatar), a project's panel, an approval, a new schedule.
    var account = false
    var panel: String?
    var panelPage = PanelPage.threads
    var approval: String?
    var newSchedule = false
    var newScheduleProject = ""
    var inspector = true
    var focusComposer = 0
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
            case .threads(let p): openPanel(p, .threads)
            case .search: tab = .projects; projectsPath = []; searching = true
            case .settings: account = true
            case .machines: tab = .machines; machinesView = .machines; machinesPath = []
            case .agents: tab = .machines; machinesView = .agents; machinesPath = []
            case .credentials: tab = .machines; machinesView = .credentials; machinesPath = []
            case .machine, .agent, .credential: tab = .machines; machinesPath = [r]
            case .schedules: tab = .schedules; schedulesPath = []
            case .schedule, .scheduleRun: tab = .schedules; schedulesPath = [r]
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
            case .threads(let p): openPanel(p, .threads)
            case .library(let p): if let p { openPanel(p, .files) } else { select(r) }
            case .settings, .search, .inbox, .machines, .agents, .credentials, .schedules: select(r)
            default:
                if panel != nil { panel = nil }
                if approval != nil { approval = nil }
                switch tab {
                case .projects: projectsPath.append(r)
                case .inbox: inboxPath.append(r)
                case .schedules: schedulesPath.append(r)
                case .machines: machinesPath.append(r)
                }
            }
            return
        }
        switch r {
        case .inbox, .machines, .agents, .credentials, .settings, .search, .chat, .threads, .schedules, .library:
            select(r)
        case .approval:
            if section != .inbox { section = .inbox }
            path = [r]
        default:
            path.append(r)
        }
    }

    func openPanel(_ project: String, _ page: PanelPage) {
        panelPage = page
        panel = project
    }

    func goChat() {
        if let p = lastProject { select(.chat(p)) }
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
        case .chat, .thread, .takeover, .approval: true
        default: false
        }
    }

    @ViewBuilder private var screen: some View {
        switch route {
        case .chat(let p): ChatScreen(project: p).modifier(ZoomDestination(id: p))
        case .threads(let p): ThreadsScreen(project: p)
        case .schedules(let p): SchedulesScreen(project: p)
        case .schedule(let p, let id): ScheduleDetailScreen(project: p, id: id)
        case .scheduleRun(let p, let id, let run): ScheduleRunScreen(project: p, schedule: id, run: run)
        case .library(let p): LibraryScreen(project: p)
        case .thread(let id): ThreadScreen(id: id)
        case .takeover(let id): TakeoverScreen(id: id)
        case .inbox: InboxScreen()
        case .approval(let id): ApprovalScreen(id: id)
        case .machines: MachinesScreen()
        case .machine(let id): MachineDetailScreen(id: id)
        case .agents: AgentsScreen()
        case .agent(let id): AgentDetailScreen(id: id)
        case .credentials: CredentialsScreen()
        case .credential(let key): CredentialDetailScreen(key: key)
        case .settings: SettingsScreen()
        case .search: SearchScreen()
        }
    }
}
