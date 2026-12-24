public enum Route: Hashable, Codable, Sendable {
    case chat(String)
    case overview(String)
    case project(String)
    case projectMachines(String)
    case runsOn(String)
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
    case machineAgents(String)
    case machineProjects(String)
    case machineDetails(String)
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
        case .chat(let p), .overview(let p), .project(let p), .projectMachines(let p), .runsOn(let p), .newThread(let p), .files(let p, _),
            .artifact(let p, _), .schedule(let p, _), .scheduleRun(let p, _, _), .change(.pull(let p, _, _, _)):
            p
        case .file(let spot): spot.project
        case .thread(let id), .change(.work(let id)): thread(id)
        default: nil
        }
    }

    public var part: MachinesPart? {
        switch self {
        case .machines, .machine, .machineAgents, .machineProjects, .machineDetails: .machines
        case .agents, .harness: .agents
        case .credentials, .credential: .connections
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

    public var isPull: Bool { if case .pull = self { true } else { false } }
}

public enum PhoneTab: Hashable, CaseIterable, Sendable {
    case projects, inbox, agenda, machines, search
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

public enum MachinesPart: String, CaseIterable, Sendable {
    case machines = "Machines"
    case agents = "Agents"
    case connections = "Connections"
}
