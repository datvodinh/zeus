/// The list beside the strip of icons. Only the projects are yours to hide, and in a narrow window they give way for the pane.
/// Whether they do is asked with every answer, never written down: told of the pane first and of the list after that, the words
/// of the page went to two places.
public struct DeskSide: Equatable, Sendable {
    /// Whether you want the projects where there is room for them.
    public private(set) var kept: Bool
    /// Where they give way an iPad can show them over the page.
    public private(set) var over = false

    public init(kept: Bool = true) { self.kept = kept }

    public static func folds(on tab: PhoneTab) -> Bool { tab == .projects }

    /// Whether what is chosen in its list fills the page beside it.
    public static func turns(on tab: PhoneTab) -> Bool { tab == .inbox || tab == .agents || tab == .keys }

    public func shown(on tab: PhoneTab, gives: Bool, full: Bool = true) -> Bool {
        Self.folds(on: tab) ? gives ? over : kept : Self.turns(on: tab) && full
    }

    /// Whether it takes room from the page.
    public func beside(on tab: PhoneTab, gives: Bool, full: Bool = true) -> Bool {
        Self.folds(on: tab) ? kept && !gives : Self.turns(on: tab) && full
    }

    public mutating func shows(_ on: Bool, gives: Bool) { if gives { over = on } else { kept = on } }

    /// The pane has come or gone. A list that lay over the page is away the next time.
    public mutating func turns() { over = false }
}
