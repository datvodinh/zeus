public enum Route: Hashable, Codable, Sendable {
    case chat(String)
    case overview(String)
    case project(String)
    case projectMachines(String)
    case archived
    case thread(String)
    case newThread(String)
    case change(ChangeTarget)
    case files(String, String)
    case file(FileSpot)
    case artifact(String, String)
    case schedule(String, String)
    case scheduleRun(String, String, String)
    case inbox
    case inboxItem(String)
    case agenda
    case machines
    case machine(String)
    case desktop(String)
    case agents
    case harness(String)
    case credentials
    case credential(String)
    case settings
    case search
}

extension Route {
    public func project(of thread: (String) -> String?) -> String? {
        switch self {
        case .chat(let p), .overview(let p), .project(let p), .projectMachines(let p), .newThread(let p), .files(let p, _),
            .artifact(let p, _), .schedule(let p, _), .scheduleRun(let p, _, _), .change(.pull(let p, _, _, _)):
            p
        case .file(let spot): spot.project
        case .thread(let id), .change(.work(let id)): thread(id)
        default: nil
        }
    }

    /// The place of the desk it belongs to, for the machines and the two lists that stand beside them there. On a phone all three
    /// are in the Machines tab.
    public var place: PhoneTab? {
        switch self {
        case .machines, .machine: .machines
        case .agents, .harness: .agents
        case .credentials, .credential: .keys
        default: nil
        }
    }
}

public struct FileSpot: Hashable, Codable, Sendable {
    public let project: String
    public let path: String
    public let line: Int?

    public init(project: String, path: String, line: Int? = nil) {
        self.project = project
        self.path = path
        self.line = line
    }
}

public enum ChangeTarget: Hashable, Codable, Sendable {
    case pull(project: String, repo: String, number: Int32, stream: String)
    case work(thread: String)
}

/// The places of the app. The agents and the keys have one of their own on the desk only.
public enum PhoneTab: Hashable, CaseIterable, Sendable {
    case projects, inbox, agenda, machines, agents, keys, search
}

/// What a phone's Machines tab turns between. Its keys are a page behind the agents.
public enum MachinesPart: String, CaseIterable, Sendable {
    case machines = "Machines"
    case agents = "Agents"
}

public enum OverviewTab: String, CaseIterable, Sendable {
    case threads = "Threads"
    case files = "Files"
    case schedules = "Schedules"

    public var key: Character {
        switch self {
        case .threads: "1"
        case .files: "2"
        case .schedules: "3"
        }
    }
}
