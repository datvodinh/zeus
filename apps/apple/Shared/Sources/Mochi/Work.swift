import Foundation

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

extension Work {
    private static let begins: [(Work, [String])] = [
        (.wait, ["wait"]),
        (.send, ["push", "send", "sent", "ship", "pay", "paid", "tell", "told", "start", "merg", "post", "deploy", "releas"]),
        (.screen, ["right-click", "double-click", "click", "typ", "scroll", "press", "using"]),
        (.search, ["search", "look", "find", "found", "fetch", "list"]),
        (.read, ["read", "open", "check", "match", "compar", "review"]),
        (
            .write,
            [
                "writ", "wrote", "draft", "cut", "trim", "rewr", "prepar", "edit", "chang", "updat", "show", "report", "creat", "add", "fix",
                "mak"
            ]
        ),
        (.think, ["think", "thought", "plan", "pick", "decid"])
    ]

    public init(words: String) {
        let said = words.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        self = Self.begins.first { $0.1.contains { said.hasPrefix($0) } }?.0 ?? .run
    }
}
