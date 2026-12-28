import SwiftUI

public enum Ground: Sendable {
    /// The pane stands on the page's own color. `side` is the gray of the sidebar, and `float` a pane that floats.
    case page, pane, card, sheet, side, float

    /// Whether it is the window's own color, on which a card has its thin line of light.
    public var open: Bool { self == .page || self == .pane }

    /// Whether it is the pane's, which has less room at its sides than a page.
    public var narrow: Bool { self == .pane || self == .float }

    /// What stands on a card of it.
    public var within: Self { open || self == .float ? .card : self }

    public var fill: Color {
        switch self {
        case .page, .pane: Theme.bg2
        case .card: Theme.fill
        case .sheet: Theme.fillCard
        case .side: Theme.fillPane
        case .float: Theme.fillRaised
        }
    }

    public var button: Color { open ? Theme.bg3 : Theme.fill }

    public var back: Color {
        switch self {
        case .page, .pane, .card: Theme.bg
        case .sheet: Theme.sheet
        case .side: Theme.panelTop
        case .float: Theme.raisedTop
        }
    }
}

extension Kit {
    /// From the edges of the pane to what is in it, and from the bar of any page of the desk to its first card or to the top of its
    /// first letters.
    public static var paneSide: CGFloat { pick(16, pad: 16, mac: 20) }
    public static var paneTop: CGFloat { pick(2, pad: 17, mac: 12) }
    /// What a row lies on when it is marked reaches this near to the edge of a column. Its words stand in by the rest.
    public static let tileEdge: CGFloat = 8
    public static var tileSide: CGFloat { paneSide - tileEdge }
}

extension EnvironmentValues {
    @Entry public var ground = Ground.page
}

private struct Backed: ViewModifier {
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        content
            .scrollContentBackground(.hidden)
            .background { if !ground.narrow, ground != .side { ground.back.ignoresSafeArea() } }
    }
}

extension View {
    public func screen() -> some View { modifier(Backed()) }
}
