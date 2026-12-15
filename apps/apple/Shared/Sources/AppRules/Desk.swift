/// Which of the two layouts a window draws: the iPhone's tabs, or the desk (the Mac's window: the sidebar, the main
/// column and the pane beside the chat).
public enum AppLayout: Sendable, Equatable {
    case phone
    case desk

    /// The Mac is always the desk. An iPad is the desk in a regular width and the phone in a compact one (Slide Over, a
    /// narrow split). An iPhone is always the phone: lying on its side it reports a regular width, and switching there
    /// would rebuild the app under the screen being watched.
    public static func of(mac: Bool, phone: Bool, compactWidth: Bool) -> Self {
        if mac { return .desk }
        return phone || compactWidth ? .phone : .desk
    }
}

/// The desk's columns (mac-spec v1.1, The window), shared by the Mac and the iPad.
public enum Desk {
    /// With the pane open, a window narrower than this hides the sidebar behind its button.
    public static let tight = 1100.0

    public static func sidebarHidden(paneOpen: Bool, width: Double) -> Bool { paneOpen && width < tight }

    /// The project whose chat fills the main column: the last one opened while it still exists, else the first; none
    /// while Inbox, Schedules or Machines is the main column.
    public static func chat(tab: PhoneTab, last: String?, projects: [String]) -> String? {
        guard tab == .projects else { return nil }
        if let last, projects.contains(last) { return last }
        return projects.first
    }

    /// The pane opens only beside a chat.
    public static func paneShown(chat: String?, open: Bool) -> Bool { chat != nil && open }

    /// The pane is 450 wide until you drag its edge, and never under 360.
    public static let pane = 450.0
    public static let paneMin = 360.0
    /// The main column keeps this much however wide the pane is dragged.
    public static let mainMin = 400.0

    /// The widest the pane goes in a window this wide, beside a sidebar this wide (0 when it is tucked away).
    public static func paneMax(width: Double, sidebar: Double) -> Double { max(paneMin, width - sidebar - mainMin) }
}

/// The desk's projects column as a value: the project whose chat is in the main column, whether the pane beside it is
/// open, and the pages over the pane's Overview. The iPhone holds the same as one stack: the chat, the Overview, the
/// pages. An iPad that changes width moves between the two and keeps the page on top.
public struct DeskPane: Equatable, Sendable {
    public var project: String?
    public var open: Bool
    public var pages: [Route]

    public init(project: String?, open: Bool, pages: [Route]) {
        self.project = project
        self.open = open
        self.pages = pages
    }

    /// The desk's reading of an iPhone Projects stack: its last chat or Overview names the project, and what is pushed
    /// over that goes in the pane.
    public init(phone stack: [Route]) {
        let at = stack.lastIndex { Self.anchor($0) != nil }
        let pages = Array(stack[(at.map { $0 + 1 } ?? 0)...])
        let onOverview = at.map { if case .overview = stack[$0] { true } else { false } } ?? false
        self.init(project: at.flatMap { Self.anchor(stack[$0]) }, open: onOverview || !pages.isEmpty, pages: pages)
    }

    /// The iPhone's Projects stack for this desk. A closed pane keeps no pages.
    public var phone: [Route] {
        guard let project else { return open ? pages : [] }
        return open ? [.chat(project), .overview(project)] + pages : [.chat(project)]
    }

    private static func anchor(_ r: Route) -> String? {
        switch r {
        case .chat(let p), .overview(let p): p
        default: nil
        }
    }
}

/// The Go menu's Command 1 to 4 on the desk: the open project's chat, then the Overview's three tabs in the pane.
public enum GoPage: String, CaseIterable, Sendable {
    case chat = "Chat"
    case threads = "Threads"
    case files = "Files"
    case schedules = "Schedules"

    public var key: Character {
        switch self {
        case .chat: "1"
        case .threads: "2"
        case .files: "3"
        case .schedules: "4"
        }
    }

    /// The Overview tab it opens in the pane; none for the chat.
    public var overview: OverviewTab? {
        switch self {
        case .chat: nil
        case .threads: .threads
        case .files: .files
        case .schedules: .schedules
        }
    }
}
