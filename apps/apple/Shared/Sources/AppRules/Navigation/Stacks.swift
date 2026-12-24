public struct Stacks: Equatable, Sendable {
    public var tab: PhoneTab
    private var pages: [PhoneTab: [Route]]

    public init(tab: PhoneTab = .projects, _ pages: [PhoneTab: [Route]] = [:]) {
        self.tab = tab
        self.pages = pages.filter { !$0.value.isEmpty }
    }

    public subscript(_ t: PhoneTab) -> [Route] {
        get { pages[t] ?? [] }
        set { pages[t] = newValue.isEmpty ? nil : newValue }
    }

    public var current: [Route] {
        get { self[tab] }
        set { self[tab] = newValue }
    }

    public mutating func select(_ t: PhoneTab, _ path: [Route] = []) {
        tab = t
        self[t] = path
    }

    public mutating func push(_ r: Route) { current.append(r) }

    public mutating func back() { _ = current.popLast() }

    @discardableResult
    public mutating func returnTo(_ r: Route) -> Bool {
        guard let i = current.lastIndex(of: r) else { return false }
        current = Array(current.prefix(i + 1))
        return true
    }

    @discardableResult
    public mutating func replaceTop(with r: Route) -> Bool {
        guard !current.isEmpty else { return false }
        current[current.count - 1] = r
        return true
    }

    public func barHidden(_ t: PhoneTab) -> Bool { !self[t].isEmpty }
}
