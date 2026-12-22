/// A place in the app. Sidebar sections on the Mac and iPad; pushed screens everywhere.
public enum Route: Hashable, Codable, Sendable {
    case chat(String)
    case threads(String)
    case schedules(String)
    case allSchedules
    case schedule(String, String)
    case scheduleRun(String, String, String)
    case library(String?)
    case thread(String)
    /// One step of a thread, its full output: the thread, then the call.
    case call(String, String)
    case change(ChangeTarget)
    case changedFile(ChangeTarget, String)
    case overview(String)
    case files(String, String)
    /// A project's artifacts (See all), and one of them by name.
    case artifacts(String)
    case artifact(String, String)
    case newThread(String)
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
    /// iPhone: chat, Overview, thread, artifact and control pages own the whole screen, as on the boards; the tab bar
    /// hides while one is anywhere in the tab's stack, so a page pushed over one keeps it hidden.
    public var ownsScreen: Bool {
        switch self {
        case .chat, .thread, .call, .change, .changedFile, .overview, .newThread, .control, .approval, .inboxItem, .artifact: true
        default: false
        }
    }

    /// The control page, where you drive a remote screen.
    public var drivesScreen: Bool {
        switch self {
        case .control: true
        default: false
        }
    }
}

/// A pull request, or a thread's work before it is one. `stream` is the chat or thread it was opened from, which says
/// when it changes.
public enum ChangeTarget: Hashable, Codable, Sendable {
    case pull(project: String, repo: String, number: Int32, stream: String)
    case work(thread: String)

    public var isPull: Bool { if case .pull = self { true } else { false } }
    public var title: String { isPull ? "Pull Request" : "Changes" }
}

/// iPhone: four tabs, one per kind of thing.
public enum PhoneTab: Hashable, CaseIterable, Sendable {
    case projects, inbox, schedules, machines
}

/// A project's Overview tabs.
public enum OverviewTab: String, CaseIterable, Sendable {
    case threads = "Threads"
    case files = "Files"
    case schedules = "Schedules"
}
