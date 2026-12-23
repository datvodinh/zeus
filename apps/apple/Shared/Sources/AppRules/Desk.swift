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
    public let tight: Double

    public static let mac = Self(sidebar: 240, sidebarMin: 200, sidebarMax: 320, pane: 400, paneWide: 560, paneMin: 320, tight: 1000)
    public static let pad = Self(sidebar: 288, sidebarMin: 288, sidebarMax: 288, pane: 400, paneWide: 520, paneMin: 360, tight: 1100)

    public static func of(mac: Bool) -> Self { mac ? .mac : .pad }

    public func sidebarHidden(paneOpen: Bool, width: Double) -> Bool { paneOpen && width < tight }

    public func sidebar(dragged: Double) -> Double { min(sidebarMax, max(sidebarMin, dragged)) }

    public func paneMax(width: Double, sidebar: Double) -> Double { max(paneMin, width - sidebar - Desk.mainMin) }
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
