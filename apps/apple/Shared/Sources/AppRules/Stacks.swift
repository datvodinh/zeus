/// iPhone: the tab you are on and one stack of pushed pages per tab. The Mac's window reads the same stacks side by
/// side. A value, so its rules are tested without the app.
public struct Stacks: Equatable, Sendable {
    public var tab: PhoneTab
    public var projects: [Route]
    public var inbox: [Route]
    public var schedules: [Route]
    public var machines: [Route]

    public init(
        tab: PhoneTab = .projects, projects: [Route] = [], inbox: [Route] = [], schedules: [Route] = [],
        machines: [Route] = []
    ) {
        self.tab = tab
        self.projects = projects
        self.inbox = inbox
        self.schedules = schedules
        self.machines = machines
    }

    /// A tab's stack.
    public subscript(_ t: PhoneTab) -> [Route] {
        get {
            switch t {
            case .projects: projects
            case .inbox: inbox
            case .schedules: schedules
            case .machines: machines
            }
        }
        set {
            switch t {
            case .projects: projects = newValue
            case .inbox: inbox = newValue
            case .schedules: schedules = newValue
            case .machines: machines = newValue
            }
        }
    }

    /// The current tab's stack.
    public var current: [Route] {
        get { self[tab] }
        set { self[tab] = newValue }
    }

    /// Goes to a tab and sets its stack (empty for the tab's root page).
    public mutating func select(_ t: PhoneTab, _ path: [Route] = []) {
        tab = t
        self[t] = path
    }

    /// Pushes a page on the current tab.
    public mutating func push(_ r: Route) { current.append(r) }

    /// Pops the current tab's top page; nothing on an empty stack.
    public mutating func back() { _ = current.popLast() }

    /// Pops the current tab back to the last `r` in it. False, and nothing changes, when `r` is not in it.
    @discardableResult
    public mutating func returnTo(_ r: Route) -> Bool {
        guard let i = current.lastIndex(of: r) else { return false }
        current = Array(current.prefix(i + 1))
        return true
    }

    /// Swaps the page on top of the current tab for another. False, and nothing changes, on an empty stack.
    @discardableResult
    public mutating func replaceTop(with r: Route) -> Bool {
        guard !current.isEmpty else { return false }
        current[current.count - 1] = r
        return true
    }

    /// Whether a tab's bar is hidden: while a page that owns the screen is anywhere in its stack, so a page pushed over
    /// one keeps the bar hidden and the bar comes back on the pop that removes the last one.
    public func barHidden(_ t: PhoneTab) -> Bool { Self.barHidden(self[t]) }

    /// The same rule for one stack, for a reader that watches only that stack.
    public static func barHidden(_ stack: [Route]) -> Bool { stack.contains(where: \.ownsScreen) }
}
