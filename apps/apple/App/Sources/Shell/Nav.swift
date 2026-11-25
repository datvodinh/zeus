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

enum PhoneTab: Hashable {
    case projects, inbox, library, search
}

@MainActor
@Observable
final class Nav {
    /// Mac and iPad: the sidebar section, and what's pushed on it.
    var section: Route?
    var path: [Route] = []
    /// Bumped when the sidebar picks the section already open, so its stack starts fresh instead of popping.
    var resets = 0
    /// iPhone: one stack per tab.
    var tab: PhoneTab = .projects
    var projectsPath: [Route] = []
    var inboxPath: [Route] = []
    var libraryPath: [Route] = []
    var searchPath: [Route] = []
    var query = ""
    var inspector = true
    var focusComposer = 0
    var newProject = false
    var compact = false
    var lastProject: String?

    func select(_ r: Route) {
        if compact {
            switch r {
            case .inbox: tab = .inbox; inboxPath = []
            case .approval: tab = .inbox; inboxPath = [r]
            case .library(nil): tab = .library; libraryPath = []
            case .search: tab = .search
            default: tab = .projects; projectsPath = [r]
            }
            return
        }
        if section == r, !path.isEmpty { resets += 1 }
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
            switch tab {
            case .projects: projectsPath.append(r)
            case .inbox: inboxPath.append(r)
            case .library: libraryPath.append(r)
            case .search: searchPath.append(r)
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

    func goChat() {
        if let p = lastProject { select(.chat(p)) }
    }

    func back() {
        if compact {
            switch tab {
            case .projects: _ = projectsPath.popLast()
            case .inbox: _ = inboxPath.popLast()
            case .library: _ = libraryPath.popLast()
            case .search: _ = searchPath.popLast()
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

    /// Chat, thread, take-over and approval screens own the whole iPhone screen, as on the boards.
    private var fullScreen: Bool {
        switch route {
        case .chat, .thread, .takeover, .approval: true
        default: false
        }
    }

    @ViewBuilder private var screen: some View {
        switch route {
        case .chat(let p): ChatScreen(project: p)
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
