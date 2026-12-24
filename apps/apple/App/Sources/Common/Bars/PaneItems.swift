import DesignSystem
import SwiftUI

struct PaneItems<Title: View, Buttons: View>: ToolbarContent {
    let back: (() -> Void)?
    let hasButtons: Bool
    let title: Title
    var beside: [AnyView] = []
    let buttons: Buttons

    var body: some ToolbarContent {
        #if os(macOS)
            if let back {
                ToolbarItem {
                    Button(action: back) { Image(systemName: "chevron.left") }
                        .buttonStyle(BarIcon())
                        .help("Back (\u{2318}[)")
                        .accessibilityLabel("Back")
                        .accessibilityIdentifier("pane-back")
                }
                .sharedBackgroundVisibility(.hidden)
            }
            ToolbarItem { title }.sharedBackgroundVisibility(.hidden)
            ToolbarSpacer(.flexible)
            if !beside.isEmpty {
                ToolbarItem { HStack(spacing: 2) { ForEach(beside.indices, id: \.self) { beside[$0] } }.buttonStyle(BarIcon()) }
                    .sharedBackgroundVisibility(.hidden)
            }
            if hasButtons { ToolbarItem { buttons.buttonStyle(BarIcon()) }.sharedBackgroundVisibility(.hidden) }
            ToolbarItem { PaneToggle().buttonStyle(BarIcon()) }.sharedBackgroundVisibility(.hidden)
        #else
            if let back {
                ToolbarItem(placement: .topBarLeading) {
                    Button(action: back) { Image(systemName: "chevron.left") }.accessibilityLabel("Back").accessibilityIdentifier("pane-back")
                }
            }
            ToolbarItem(placement: .topBarLeading) { title }.sharedBackgroundVisibility(.hidden)
            if let first = beside.first {
                ToolbarItem(placement: .topBarTrailing) { first }
                ToolbarSpacer(.fixed, placement: .topBarTrailing)
            }
            if beside.count > 1 {
                ToolbarItem(placement: .topBarTrailing) { beside[1] }
                ToolbarSpacer(.fixed, placement: .topBarTrailing)
            }
            if hasButtons { ToolbarItem(placement: .topBarTrailing) { buttons } }
            ToolbarSpacer(.fixed, placement: .topBarTrailing)
            ToolbarItem(placement: .topBarTrailing) { PaneToggle() }
        #endif
    }
}

struct BarIcon: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration) }

    private struct Drawn: View {
        @State private var over = false
        let configuration: Configuration

        var body: some View {
            configuration.label
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(over ? Theme.text : Theme.text2)
                .frame(width: 32, height: 32)
                .background(over ? Theme.hover : .clear, in: .circle)
                .contentShape(Circle())
                .scaleEffect(configuration.isPressed ? 0.94 : 1)
                .animation(configuration.isPressed ? .easeOut(duration: 0.09) : .snap, value: configuration.isPressed)
                .onHover { over = $0 }
        }
    }
}

struct PaneToggle: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        let what = "\(nav.paneShown ? "Hide" : "Show") \(nav.tab == .projects ? "Threads" : "Details")"
        Button {
            nav.togglePane()
        } label: {
            Image(systemName: "sidebar.right")
        }
        .help("\(what) (\u{2325}\u{2318}I)")
        .accessibilityLabel(what)
        .accessibilityIdentifier("open-threads")
    }
}
