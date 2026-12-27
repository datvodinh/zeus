import DesignSystem
import Mochi
import SwiftUI

struct BarTitle<Line: View>: View {
    @Environment(\.connecting) private var connecting
    @Environment(\.barHost) private var host
    @Environment(\.titleRoom) private var room
    let title: BarName
    let place: BarPlace
    let action: (() -> Void)?
    let line: Line

    private var alone: Bool { Kit.pointer && place == .page && host == .alone }
    private var presses: Bool { action != nil || title.menu != nil }
    /// What scrolls goes on behind a title in the pane, so there each has glass of its own.
    private var glass: Bool { !alone && (place == .page ? presses : !title.name.isEmpty || title.look != nil || title.field != nil) }
    private var high: CGFloat { Kit.pick(44, pad: 44, mac: place == .page ? 40 : 34) }
    private var side: CGFloat { Kit.pick(18, pad: 18, mac: place == .page ? 18 : 14) }
    private var lone: Bool { title.look == nil && Line.self == EmptyView.self }
    private var said: String { title.label.isEmpty ? title.name : title.label }
    private var lead: CGFloat { host == .column && place == .page ? title.lead - Kit.pick(4, pad: 4, mac: 0) : alone ? 4 : 8 }

    var body: some View {
        if let field = title.field {
            field.padding(.horizontal, glass ? side : 8).frame(height: high).modifier(OnCapsule(on: glass)).frame(maxWidth: room, alignment: .leading)
        } else if let menu = title.menu {
            Menu {
                menu
            } label: {
                words
            }
            .menuStyle(.button)
            .menuIndicator(.hidden)
            .buttonStyle(TitlePress(glass: glass))
            .fixedSize()
            .accessibilityLabel(said)
            .accessibilityIdentifier(title.id)
        } else if let action {
            Button(action: action) { words }
                .buttonStyle(TitlePress(glass: glass))
                .accessibilityElement(children: .combine)
                .accessibilityLabel(said)
                .accessibilityValue([title.extra, title.says].filter { !$0.isEmpty }.joined(separator: ", "))
                .accessibilityIdentifier(title.id)
                .modifier(OpensSettings(project: title.project))
        } else {
            words.modifier(OnCapsule(on: glass)).accessibilityElement(children: .combine).accessibilityAddTraits(.isHeader).accessibilityIdentifier(title.id)
        }
    }

    private var words: some View { AtMost(room) { row }.contentShape(Capsule()) }

    private var row: some View {
        HStack(spacing: 10) {
            if let look = title.look {
                // Each project has a face of its own. One for all would change its clothes on the way to the next.
                Face(look, mood: title.mood, size: place == .page ? BarName.face : Kit.pick(32, pad: 32, mac: 28)).id(title.project)
            }
            VStack(alignment: .leading, spacing: 0) {
                HStack(alignment: .firstTextBaseline, spacing: 6) {
                    Text(title.name).font(lone ? .role(.name) : .role(.body, .semibold)).foregroundStyle(Theme.text)
                    if !title.extra.isEmpty {
                        Text(title.extra)
                            .font(.role(.small))
                            .monospacedDigit()
                            .foregroundStyle(Theme.text3)
                            .contentTransition(.numericText())
                            .fixedSize()
                            .transition(.opacity)
                    }
                }
                .transaction(value: title.name) { $0.animation = nil }
                .animation(.settle, value: title.extra)
                Group { if connecting, place == .page { Text("Connecting") } else { line } }
                    .font(.role(.small))
                    .foregroundStyle(Theme.text2)
                    .monospacedDigit()
            }
            .lineLimit(1)
        }
        .padding(.leading, title.look == nil ? glass ? side : lead : Kit.pointer && place != .page ? 3 : 6)
        .padding(.trailing, glass ? side : 8)
        .frame(height: high)
    }
}

private struct OnCapsule: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View { if on { content.glassEffect(.regular, in: .capsule) } else { content } }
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
