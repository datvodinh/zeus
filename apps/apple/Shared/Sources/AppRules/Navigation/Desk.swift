public enum AppLayout: Sendable, Equatable {
    case phone
    case desk

    public static func of(mac: Bool, phone: Bool, compactWidth: Bool) -> Self {
        if mac { return .desk }
        return phone || compactWidth ? .phone : .desk
    }
}

public struct DeskColumns: Sendable, Equatable {
    public let sidebar: Double
    public let sidebarMin: Double
    public let sidebarMax: Double
    public let pane: Double
    public let paneWide: Double
    public let paneMin: Double
    public let lights: Double
    public let tight: Double

    public static let mac = Self(sidebar: 240, sidebarMin: 200, sidebarMax: 320, pane: 400, paneWide: 560, paneMin: 320, lights: 72, tight: 1000)
    public static let pad = Self(sidebar: 288, sidebarMin: 240, sidebarMax: 384, pane: 400, paneWide: 520, paneMin: 360, lights: 0, tight: 1100)

    public static func of(mac: Bool) -> Self { mac ? .mac : .pad }

    /// Whether a window has no room for the sidebar, a page and a pane at once. The sidebar gives way for the pane there
    /// (`DeskSide`), so each of the two is as wide as if there were no other.
    public func narrow(_ width: Double) -> Bool { width < tight }

    public func sidebar(dragged: Double, most: Double = .infinity) -> Double { min(sidebarMax, max(sidebarMin, min(dragged, most))) }

    /// As wide as a sidebar may be beside the page, and beside a pane that is open.
    public func sidebarMost(width: Double, paneOpen: Bool) -> Double { width - Desk.mainMin - (paneOpen && !narrow(width) ? paneMin : 0) }

    /// As wide as a pane may be in a window of which the sidebar takes this much.
    public func paneMost(width: Double, sidebar: Double) -> Double {
        let taken = narrow(width) ? 0 : sidebar
        return paneMax(room: width - taken, sidebar: taken > 0)
    }

    /// As wide as a pane may be in the room beside the sidebar. Without one the window's own buttons stand over the page.
    public func paneMax(room: Double, sidebar: Bool) -> Double { max(paneMin, room - (sidebar ? 0 : lights) - Desk.mainMin) }

    public func pane(dragged: Double, most: Double) -> Double { min(max(paneMin, most), max(paneMin, dragged)) }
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
        case .inbox, .search: false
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
