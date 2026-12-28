public enum AppLayout: Sendable, Equatable {
    case phone
    case desk

    public static func of(mac: Bool, phone: Bool, compactWidth: Bool) -> Self {
        if mac { return .desk }
        return phone || compactWidth ? .phone : .desk
    }
}

/// How wide the columns of a window are. The strip of icons always stands at its left edge. The list right of it and the pane
/// at the other edge come and go.
public struct DeskColumns: Sendable, Equatable {
    public let strip: Double
    public let list: Double
    public let listMin: Double
    public let listMax: Double
    public let pane: Double
    public let paneWide: Double
    public let paneMin: Double
    public let tight: Double

    public static let mac = Self(strip: 52, list: 260, listMin: 220, listMax: 340, pane: 414, paneWide: 560, paneMin: 320, tight: 1040)
    public static let pad = Self(strip: 66, list: 262, listMin: 232, listMax: 360, pane: 394, paneWide: 520, paneMin: 360, tight: 1100)

    public static func of(mac: Bool) -> Self { mac ? .mac : .pad }

    /// Whether a window has no room for the list, a page and a pane at once. The list gives way for the pane there
    /// (`DeskSide`), so each of the two is as wide as if there were no other.
    public func narrow(_ width: Double) -> Bool { width < tight }

    /// Where the columns stand in a window with this beside its page.
    public func places(in window: Double, _ beside: DeskBeside) -> DeskPlaces {
        let list = list(dragged: beside.list, most: listMost(in: window, paned: beside.paned))
        let pane = pane(dragged: beside.pane, most: paneMost(in: window, list: beside.listed ? list : 0))
        return DeskPlaces(window: window, strip: strip, list: list, pane: pane, ahead: beside.listed ? list : 0, under: beside.paned ? pane : 0)
    }

    public func list(dragged: Double, most: Double) -> Double { min(listMax, max(listMin, min(dragged, most))) }

    public func pane(dragged: Double, most: Double) -> Double { min(max(paneMin, most), max(paneMin, dragged)) }

    /// As wide as the list may be beside the page, and beside a pane that is open.
    public func listMost(in window: Double, paned: Bool) -> Double {
        window - strip - Desk.mainMin - (paned && !narrow(window) ? paneMin : 0)
    }

    /// As wide as the pane may be beside the page and a list of this width.
    public func paneMost(in window: Double, list: Double) -> Double {
        max(paneMin, window - strip - (narrow(window) ? 0 : list) - Desk.mainMin)
    }
}

/// What stands beside the page of a window, and how wide you made it.
public struct DeskBeside: Equatable, Sendable {
    public var listed: Bool
    public var paned: Bool
    public var list: Double
    public var pane: Double

    public init(listed: Bool, paned: Bool, list: Double, pane: Double) {
        (self.listed, self.paned, self.list, self.pane) = (listed, paned, list, pane)
    }
}

/// Where the columns of a window stand. A list or a pane that is away has the width it comes back with.
public struct DeskPlaces: Equatable, Sendable {
    public let window: Double
    public let strip: Double
    public let list: Double
    public let pane: Double
    /// How far the list and the pane lie over the room between the strip and the window's other edge.
    public let ahead: Double
    public let under: Double

    /// Where the page begins, and how wide it is.
    public var lead: Double { strip + ahead }
    public var page: Double { window - lead - under }
}

public enum Desk {
    public static let mainMin = 400.0

    public static func chat(tab: PhoneTab, last: String?, projects: [String]) -> String? {
        guard tab == .projects else { return nil }
        if let last, projects.contains(last) { return last }
        return projects.first
    }

    public static func neighbor(of project: String?, in projects: [String], by step: Int) -> String? {
        let at = (project.flatMap { projects.firstIndex(of: $0) } ?? -1) + step
        return projects.indices.contains(at) ? projects[at] : nil
    }

    /// A finger that flicks from the pane's edge goes back in it. One that takes its time makes the pane narrower.
    public static func flicks(way: Double, across: Double, seconds: Double) -> Bool { way > 60 && abs(across) < way && seconds < 0.25 }

    public static func paneShown(tab: PhoneTab, chat: String?, open: Bool, pages: [Route]) -> Bool {
        switch tab {
        case .projects: open && chat != nil
        case .agenda, .machines: open && !pages.isEmpty
        case .inbox, .agents, .keys, .search: false
        }
    }
}

public struct DeskPane: Equatable, Sendable {
    public var project: String?
    public var open: Bool
    public var pages: [Route]

    public init(project: String?, open: Bool, pages: [Route]) {
        self.project = project
        self.open = open
        self.pages = pages
    }

    public init(phone stack: [Route]) {
        let at = stack.lastIndex { Self.anchor($0) != nil }
        let pages = Array(stack[(at.map { $0 + 1 } ?? 0)...])
        let onOverview = at.map { if case .overview = stack[$0] { true } else { false } } ?? false
        self.init(project: at.flatMap { Self.anchor(stack[$0]) }, open: onOverview || !pages.isEmpty, pages: pages)
    }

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
