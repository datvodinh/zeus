/// The list beside the strip of icons: your projects, or in the Inbox what waits for you, while anything does. Only the projects
/// are yours to hide, and in a narrow window they give way for the pane. Whether they do is asked with every answer, never written down:
/// told of the pane first and of the list after that, the words of the page went to two places.
public struct DeskSide: Equatable, Sendable {
    /// Whether you want the projects where there is room for them.
    public private(set) var kept: Bool
    /// Where they give way an iPad can show them over the page.
    public private(set) var over = false

    public init(kept: Bool = true) { self.kept = kept }

    public static func folds(on tab: PhoneTab) -> Bool { tab == .projects }

    public func shown(on tab: PhoneTab, gives: Bool, waits: Bool = true) -> Bool {
        Self.folds(on: tab) ? gives ? over : kept : tab == .inbox && waits
    }

    /// Whether it takes room from the page.
    public func beside(on tab: PhoneTab, gives: Bool, waits: Bool = true) -> Bool {
        Self.folds(on: tab) ? kept && !gives : tab == .inbox && waits
    }

    public mutating func shows(_ on: Bool, gives: Bool) { if gives { over = on } else { kept = on } }

    /// The pane has come or gone. A list that lay over the page is away the next time.
    public mutating func turns() { over = false }
}
