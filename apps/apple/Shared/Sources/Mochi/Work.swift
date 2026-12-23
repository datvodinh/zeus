public enum Work: String, CaseIterable, Sendable {
    case think, read, search, run, write, screen, tool, send, wait

    public var mood: Mood {
        switch self {
        case .think: .think
        case .read: .read
        case .search: .search
        case .run, .tool: .work
        case .write: .write
        case .screen: .screen
        case .send: .ship
        case .wait: .queue
        }
    }

    public var item: String {
        switch self {
        case .think, .send: ""
        case .read: "books"
        case .search: "magnifier"
        case .run: "laptop"
        case .write: "pencil"
        case .screen: "gamepad"
        case .tool: "wrench"
        case .wait: "mug"
        }
    }

    public var words: String {
        switch self {
        case .think: "Thinking"
        case .read: "Reading"
        case .search: "Searching"
        case .run: "Running"
        case .write: "Writing"
        case .screen: "Using an app"
        case .tool: "Using a tool"
        case .send: "Sending"
        case .wait: "Waiting"
        }
    }
}
