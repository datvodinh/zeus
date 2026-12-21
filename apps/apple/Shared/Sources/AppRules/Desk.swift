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

/// The widths of the desk's columns (design system 03, The Mac's window). The Mac's are a pointer's: the sidebar is
/// dragged between 200 and 320 from 240 and the pane starts at 400. The iPad's keep the room touch rows need.
public struct DeskColumns: Sendable, Equatable {
    public let sidebar: Double
    public let sidebarMin: Double
    public let sidebarMax: Double
    public let pane: Double
    public let paneMin: Double
    /// With the pane open, a window narrower than this hides the sidebar behind its button.
    public let tight: Double

    public static let mac = Self(sidebar: 240, sidebarMin: 200, sidebarMax: 320, pane: 400, paneMin: 320, tight: 1000)
    public static let pad = Self(sidebar: 306, sidebarMin: 306, sidebarMax: 306, pane: 450, paneMin: 360, tight: 1100)

    public static func of(mac: Bool) -> Self { mac ? .mac : .pad }

    public func sidebarHidden(paneOpen: Bool, width: Double) -> Bool { paneOpen && width < tight }

    /// A dragged sidebar width, kept inside its range.
    public func sidebar(dragged: Double) -> Double { min(sidebarMax, max(sidebarMin, dragged)) }

    /// The widest the pane goes in a window this wide, beside a sidebar this wide (0 when it is tucked away).
    public func paneMax(width: Double, sidebar: Double) -> Double { max(paneMin, width - sidebar - Desk.mainMin) }
}

/// The desk's main column and pane (design system 03, The Mac's window), shared by the Mac and the iPad.
public enum Desk {

    /// The project whose chat fills the main column: the last one opened while it still exists, else the first; none
    /// while Inbox, Schedules or Machines is the main column.
    public static func chat(tab: PhoneTab, last: String?, projects: [String]) -> String? {
        guard tab == .projects else { return nil }
        if let last, projects.contains(last) { return last }
        return projects.first
    }

    /// The project a step away from the open one in the sidebar's order, for Next and Previous Project: none past
    /// either end. With none open, Next is the first.
    public static func neighbor(of project: String?, in projects: [String], by step: Int) -> String? {
        let at = (project.flatMap { projects.firstIndex(of: $0) } ?? -1) + step
        return projects.indices.contains(at) ? projects[at] : nil
    }

    /// The pane opens only beside a chat.
    public static func paneShown(chat: String?, open: Bool) -> Bool { chat != nil && open }

    /// The main column keeps this much however wide the pane is dragged.
    public static let mainMin = 400.0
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
