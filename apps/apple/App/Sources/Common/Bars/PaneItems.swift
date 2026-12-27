import DesignSystem
import SwiftUI

/// How wide a pane is, and with it the bar over it. An object, because everything in the pane is gone through for a change
/// of the environment itself, at each step of its edge.
@MainActor
@Observable
final class PaneRoom {
    /// What the pane keeps free beside its bar.
    let less: CGFloat
    var width: CGFloat = 400
    /// Its width while you drag its edge.
    var dragged: Double?
    /// The width it had when an edge began to move, until that is over. A Mac's toolbar takes the bar for as wide as that,
    /// because AppKit lays out the whole toolbar for an item of another width. The bar itself goes along with the pane.
    var stood: CGFloat?

    init(less: CGFloat = 20) { self.less = less }

    private var now: CGFloat { dragged.map { CGFloat($0) } ?? width }
    var bar: CGFloat { now - less }
    var item: CGFloat { (stood ?? now) - less }
}

extension EnvironmentValues {
    @Entry var paneRoom: PaneRoom?
    @Entry var titleRoom: CGFloat = 360
    @Entry var paneArrives = false
}

struct PaneRow<Title: View, Buttons: View>: View {
    let room: PaneRoom?
    let end: CGFloat
    let back: (() -> Void)?
    let hasButtons: Bool
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    var body: some View {
        let _ = noted("pane-row")
        let icons = CGFloat(beside.count + (hasButtons ? 1 : 0) + (back == nil ? 0 : 1))
        let taken = Kit.pick(10, pad: 10, mac: 20) + end + icons * Kit.pick(44, pad: 44, mac: 30)
        HStack(spacing: 0) {
            if let back {
                Button(action: back) { Image(systemName: "chevron.left") }
                    .help("Back (\u{2318}[)")
                    .accessibilityLabel("Back")
                    .accessibilityIdentifier("pane-back")
            }
            title.environment(\.titleRoom, max(60, (room?.bar ?? 380) - taken)).layoutPriority(1)
            Spacer(minLength: 0)
            HStack(spacing: Kit.pick(0, pad: 0, mac: 2)) {
                ForEach(beside.indices, id: \.self) { beside[$0] }
                if hasButtons { buttons }
            }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .padding(.trailing, end)
    }
}

#if os(macOS)
    struct PaneItems<Title: View, Buttons: View>: ToolbarContent {
        let room: PaneRoom?
        var toggles = true
        let back: (() -> Void)?
        let hasButtons: Bool
        let title: Title
        var beside: [AnyView] = []
        let buttons: Buttons

        var body: some ToolbarContent {
            let end: CGFloat = toggles ? 32 : 0
            ToolbarItem(placement: .primaryAction) {
                PaneRow(room: room, end: end, back: back, hasButtons: hasButtons, title: title, beside: beside, buttons: buttons)
                    .modifier(WithThePane(room: room))
                    .mask { Rectangle().padding(.trailing, end).padding([.leading, .vertical], -20) }
                    .overlay(alignment: .trailing) { if toggles { PaneToggle().buttonStyle(BarIcon(on: true)) } }
                    .padding(.trailing, 8)
                    .modifier(AsWide(room: room))
                    .modifier(PanelTools())
                    .offset(x: -2)
                    .padding(.leading, 15)
                    .modifier(Dims())
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    private struct AsWide: ViewModifier {
        let room: PaneRoom?

        func body(content: Content) -> some View {
            content.frame(width: room?.bar ?? 380, height: 40).frame(width: room?.item ?? 380, alignment: .trailing)
        }
    }

    private struct WithThePane: ViewModifier {
        @Environment(\.paneArrives) private var arrives
        @State private var here = false
        let room: PaneRoom?

        func body(content: Content) -> some View {
            content
                .offset(x: here || !arrives ? 0 : room?.bar ?? 380)
                .transaction(value: here) {
                    $0.disablesAnimations = false
                    $0.animation = .travel
                }
                .onAppear { here = true }
        }
    }

    struct PanelTools: ViewModifier {
        func body(content: Content) -> some View {
            content.menuStyle(.button).buttonStyle(BarIcon()).offset(y: 6)
        }
    }
#endif
