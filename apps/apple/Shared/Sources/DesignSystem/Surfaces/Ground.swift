import SwiftUI

public enum Ground: Sendable {
    case page, card, sheet, pane

    public var fill: Color {
        switch self {
        case .page: Theme.bg2
        case .card: Theme.fill
        case .sheet: Theme.fillCard
        case .pane: Theme.fillPane
        }
    }

    public var button: Color { self == .page ? Theme.bg3 : Theme.fill }

    public var back: Color {
        switch self {
        case .page, .card: Theme.bg
        case .sheet: Theme.sheet
        case .pane: Theme.panelTop
        }
    }
}

extension EnvironmentValues {
    @Entry public var ground = Ground.page
}

private struct Backed: ViewModifier {
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        content
            .scrollContentBackground(.hidden)
            .background { if ground != .pane { ground.back.ignoresSafeArea() } }
    }
}

extension View {
    public func screen() -> some View { modifier(Backed()) }
}
