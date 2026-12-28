/// The sidebar of a window. One too narrow for it, a page and a pane at once has it give way for the pane.
public struct DeskSide: Equatable, Sendable {
    /// Whether it shows, which on an iPad it also can over the page.
    public private(set) var shown: Bool
    /// Whether you want it where there is room for it.
    public private(set) var kept: Bool
    /// The pane has its place.
    public private(set) var tight: Bool

    public init(shown: Bool = true, kept: Bool = true, tight: Bool = false) { (self.shown, self.kept, self.tight) = (shown, kept, tight) }

    public mutating func shows(_ on: Bool) {
        shown = on
        if !tight { kept = on }
    }

    /// It gives way for the pane or comes back. Only a change of its own moves it, so this is an update after the pane.
    public mutating func tightens(_ on: Bool) {
        guard on != tight else { return }
        tight = on
        shown = !on && kept
    }

    /// Whether it takes room from the page, known in the update in which the pane comes or goes (`gives`). Told of the pane
    /// first and of the sidebar after that, the words of the page went to two places, and what you read jumped.
    public static func beside(kept: Bool, gives: Bool) -> Bool { kept && !gives }
}
