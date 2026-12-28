import SwiftUI

public enum Ground: Sendable {
    /// The pane stands on the page's own color. `side` is the gray of the sidebar, and `float` a pane that floats and has it.
    case page, pane, card, sheet, side, float

    /// Whether it is the window's own color, on which a card has its thin line of light.
    public var open: Bool { self == .page || self == .pane }

    /// Whether it is the pane's, which has less room at its sides than a page.
    public var narrow: Bool { self == .pane || self == .float }

    public var gray: Bool { self == .side || self == .float }

    public var fill: Color {
        switch self {
        case .page, .pane: Theme.bg2
        case .card: Theme.fill
        case .sheet: Theme.fillCard
        case .side, .float: Theme.fillPane
        }
    }

    public var button: Color { open ? Theme.bg3 : Theme.fill }

    public var back: Color {
        switch self {
        case .page, .pane, .card: Theme.bg
        case .sheet: Theme.sheet
        case .side, .float: Theme.panelTop
        }
    }
}

extension Kit {
    /// From the edges of the pane to what is in it, and from the bar of any page of the desk to the first of that.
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
            .background { if !ground.narrow, !ground.gray { ground.back.ignoresSafeArea() } }
    }
}

extension View {
    public func screen() -> some View { modifier(Backed()) }
}
