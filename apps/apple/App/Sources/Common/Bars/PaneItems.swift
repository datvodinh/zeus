import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var paneRoom: CGFloat = 380
    @Entry var titleRoom: CGFloat = 360
    @Entry var paneArrives = false
}

struct PaneRow<Title: View, Buttons: View>: View {
    let room: CGFloat
    let end: CGFloat
    let back: (() -> Void)?
    let hasButtons: Bool
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    var body: some View {
        let icons = CGFloat(beside.count + (hasButtons ? 1 : 0) + (back == nil ? 0 : 1))
        let taken = Kit.pick(10, pad: 10, mac: 20) + end + icons * Kit.pick(44, pad: 44, mac: 30)
        HStack(spacing: 0) {
            if let back {
                Button(action: back) { Image(systemName: "chevron.left") }
                    .help("Back (\u{2318}[)")
                    .accessibilityLabel("Back")
                    .accessibilityIdentifier("pane-back")
            }
            title.environment(\.titleRoom, max(60, room - taken)).layoutPriority(1)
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
        let room: CGFloat
        var toggles = true
        let back: (() -> Void)?
        let hasButtons: Bool
        let title: Title
        var beside: [AnyView] = []
        let buttons: Buttons

        var body: some ToolbarContent {
            ToolbarItem(placement: .primaryAction) {
                PaneRow(room: room, end: toggles ? 32 : 0, back: back, hasButtons: hasButtons, title: title, beside: beside, buttons: buttons)
                    .modifier(WithThePane(by: room))
                    .overlay(alignment: .trailing) { if toggles { PaneToggle().buttonStyle(BarIcon(on: true)) } }
                    .padding(.trailing, 8)
                    .frame(width: room, height: 40)
                    .modifier(PanelTools())
                    .offset(x: -2)
                    .padding(.leading, 15)
                    .modifier(Dims())
                    .modifier(Quiet())
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }

    private struct WithThePane: ViewModifier {
        @Environment(\.paneArrives) private var arrives
        @State private var here = false
        let by: CGFloat

        func body(content: Content) -> some View {
            content
                .offset(x: here || !arrives ? 0 : by)
                .transaction(value: here) {
                    $0.disablesAnimations = false
                    $0.animation = .travel
                }
                .onAppear { here = true }
        }
    }

    private struct Quiet: ViewModifier {
        @ViewBuilder func body(content: Content) -> some View {
            if Animation.kind == 6 { content.transaction { $0.animation = nil } } else { content }
        }
    }

    struct PanelTools: ViewModifier {
        func body(content: Content) -> some View {
            content.menuStyle(.button).buttonStyle(BarIcon()).offset(y: 6)
        }
    }
#endif
