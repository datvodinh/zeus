/// The list beside the strip of icons. In a window too narrow for it, a page and a pane at once it gives way for the pane.
/// Whether it does is asked with every answer, never written down: told of the pane first and of the list after that, the
/// words of the page went to two places, and what you read jumped.
public struct DeskSide: Equatable, Sendable {
    /// Whether you want it where there is room for it.
    public private(set) var kept: Bool
    /// Where it gives way an iPad can show it over the page.
    public private(set) var over = false

    public init(kept: Bool = true) { self.kept = kept }

    public func shown(gives: Bool) -> Bool { gives ? over : kept }

    /// Whether it takes room from the page.
    public func beside(gives: Bool) -> Bool { kept && !gives }

    public mutating func shows(_ on: Bool, gives: Bool) { if gives { over = on } else { kept = on } }

    /// The pane has come or gone. A list that lay over the page is away the next time.
    public mutating func turns() { over = false }
}
