import ClientKit
import Components
import DesignSystem
import Mochi
import SwiftUI

enum BarPlace { case page, pane, panel }

extension EnvironmentValues {
    @Entry var barPlace = BarPlace.page
}

struct BarName {
    var name: String
    var look: Look?
    var mood: Mood?
    var extra = ""
    var label = ""
    var id = "title"
    var project: String?
    var back: (() -> Void)?
}

struct PageBar<Line: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.connecting) private var connecting
    @Environment(Nav.self) private var nav
    let title: BarName
    var action: (() -> Void)?
    @ViewBuilder let line: Line
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        content
            .navigationTitle(place == .panel ? "" : title.name)
            .inlineTitle()
            .modifier(OwnBack(on: title.back != nil))
            .safeAreaBar(edge: .top, spacing: 0) {
                if place == .panel {
                    HStack(spacing: 2) {
                        BarTitle(title: title, place: place, action: opens, line: line)
                        Spacer(minLength: 8)
                        buttons.buttonStyle(.plain)
                    }
                    .padding(.horizontal, 10)
                    .frame(height: Kit.pick(52, pad: 52, mac: 48))
                }
            }
            .overlay(alignment: .top) { if connecting, place == .page { Color.clear.frame(width: 1, height: 1).region("offline") } }
            .toolbar { items }
    }

    private var hasButtons: Bool { Buttons.self != EmptyView.self }

    private var opens: (() -> Void)? {
        if let action { return action }
        guard let project = title.project else { return nil }
        return { nav.open(.project(project)) }
    }

    @ToolbarContentBuilder private var items: some ToolbarContent {
        if place == .page, Kit.wide {
            ToolbarItem(placement: .navigation) { BarTitle(title: title, place: place, action: opens, line: line) }
                .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else if place == .page {
            ToolbarItem(placement: .principal) {
                TitleCapsule(
                    name: connecting ? "Connecting" : title.name, look: title.look, mood: title.mood, extra: connecting ? "" : title.extra,
                    label: title.label, id: title.id, action: opens)
            }
            .sharedBackgroundVisibility(.hidden)
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else if place == .pane {
            PaneItems(back: back, hasButtons: hasButtons, title: BarTitle(title: title, place: place, action: opens, line: line), buttons: buttons)
        }
    }

    private var back: (() -> Void)? {
        if let back = title.back { return back }
        return Kit.pointer && nav.paneGoesBack ? { nav.back() } : nil
    }
}

struct PaneItems<Title: View, Buttons: View>: ToolbarContent {
    let back: (() -> Void)?
    let hasButtons: Bool
    let title: Title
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
            if hasButtons { ToolbarItem { buttons.buttonStyle(BarIcon()) }.sharedBackgroundVisibility(.hidden) }
            ToolbarItem { PaneToggle().buttonStyle(BarIcon()) }.sharedBackgroundVisibility(.hidden)
        #else
            if let back {
                ToolbarItem(placement: .topBarLeading) {
                    Button(action: back) { Image(systemName: "chevron.left") }.accessibilityLabel("Back").accessibilityIdentifier("pane-back")
                }
            }
            ToolbarItem(placement: .topBarLeading) { title }.sharedBackgroundVisibility(.hidden)
            if hasButtons { ToolbarItem(placement: .topBarTrailing) { buttons } }
            ToolbarSpacer(.fixed, placement: .topBarTrailing)
            ToolbarItem(placement: .topBarTrailing) { PaneToggle() }
        #endif
    }
}

private struct OwnBack: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            content.navigationBarBackButtonHidden(on)
        #else
            content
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

private struct BarTitle<Line: View>: View {
    @Environment(Nav.self) private var nav
    let title: BarName
    let place: BarPlace
    let action: (() -> Void)?
    let line: Line

    private var glass: Bool { place == .page && action != nil }
    private var lone: Bool { title.look == nil && Line.self == EmptyView.self }

    var body: some View {
        if let action {
            Button(action: action) { words }
                .buttonStyle(TitlePress(glass: glass))
                .accessibilityElement(children: .combine)
                .accessibilityLabel(title.label.isEmpty ? title.name : title.label)
                .accessibilityIdentifier(title.id)
                .modifier(OpensSettings(project: title.project))
        } else {
            words.accessibilityElement(children: .combine).accessibilityAddTraits(.isHeader).accessibilityIdentifier(title.id)
        }
    }

    private var words: some View {
        HStack(spacing: 10) {
            if let look = title.look {
                Face(look, mood: title.mood, size: place == .page ? Kit.pick(34, pad: 34, mac: 30) : Kit.pick(32, pad: 32, mac: 28))
            }
            VStack(alignment: .leading, spacing: 0) {
                Text(title.name).font(lone ? .role(.name) : .role(.body, .semibold)).foregroundStyle(Theme.text)
                line.font(.role(.small)).foregroundStyle(Theme.text2).monospacedDigit()
            }
            .lineLimit(1)
        }
        .padding(.leading, title.look == nil ? glass ? 18 : 8 : 6)
        .padding(.trailing, glass ? 18 : 8)
        .frame(height: Kit.pick(44, pad: 44, mac: 40))
        .frame(maxWidth: 360, alignment: .leading)
        .fixedSize(horizontal: true, vertical: false)
        .contentShape(Capsule())
    }
}

private struct TitlePress: ButtonStyle {
    let glass: Bool

    func makeBody(configuration: Configuration) -> some View { Drawn(configuration: configuration, glass: glass) }

    private struct Drawn: View {
        @State private var over = false
        let configuration: Configuration
        let glass: Bool

        var body: some View {
            let down = configuration.isPressed
            if glass {
                configuration.label.scaleEffect(down ? 0.98 : 1).glassEffect(.regular.interactive(), in: .capsule)
            } else {
                configuration.label
                    .background(down ? Theme.down : over ? Theme.hover : .clear, in: .capsule)
                    .onHover { over = $0 && Kit.pointer }
            }
        }
    }
}

private struct OpensSettings: ViewModifier {
    @Environment(Nav.self) private var nav
    let project: String?

    func body(content: Content) -> some View {
        if Kit.wide, let project {
            content.popover(
                isPresented: Binding(get: { nav.projectSettings?.project == project }, set: { if !$0 { nav.projectSettings = nil } }), arrowEdge: .bottom
            ) {
                if let settings = nav.projectSettings { ProjectSettingsPopover(settings) }
            }
        } else {
            content
        }
    }
}

extension View {
    func bar<Line: View, Buttons: View>(
        _ title: BarName, action: (() -> Void)? = nil, @ViewBuilder line: () -> Line = { EmptyView() },
        @ViewBuilder buttons: () -> Buttons = { EmptyView() }
    ) -> some View {
        modifier(PageBar(title: title, action: action, line: line, buttons: buttons))
    }
}
