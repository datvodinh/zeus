import DesignSystem
import Mochi
import SwiftUI

struct BarTitle<Line: View>: View {
    @Environment(\.connecting) private var connecting
    @Environment(\.titleRoom) private var room
    @Environment(\.ground) private var ground
    let title: BarName
    let place: BarPlace
    let action: (() -> Void)?
    let line: Line

    /// On the card that floats a title is plain words, in line with the rows below.
    private var plain: Bool { ground == .float }
    private var glass: Bool { !plain && (!title.name.isEmpty || title.look != nil || title.field != nil) }
    private var high: CGFloat { Kit.pick(44, pad: 44, mac: 40) }
    private var side: CGFloat { Kit.pick(18, pad: 17, mac: 16) }

    var body: some View {
        if let field = title.field {
            field.padding(.horizontal, side).frame(height: high).floats(in: .capsule, firm: true).frame(maxWidth: room, alignment: .leading)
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
            .accessibilityLabel(title.said)
            .accessibilityIdentifier(title.id)
        } else if let action {
            Button(action: action) { words }
                .buttonStyle(TitlePress(glass: glass))
                .accessibilityElement(children: .combine)
                .accessibilityLabel(title.said)
                .accessibilityValue(title.tells)
                .accessibilityIdentifier(title.id)
                .modifier(OpensSettings(project: title.project))
        } else {
            let tells = !title.tells.isEmpty
            words.modifier(OnGlass(on: glass))
                .accessibilityElement(children: .combine)
                .accessibilityLabel(title.said, isEnabled: tells)
                .accessibilityValue(title.tells, isEnabled: tells)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier(title.id)
        }
    }

    private var words: some View { AtMost(room) { all }.contentShape(Capsule()) }

    private var all: some View {
        HStack(spacing: 9) {
            if let look = title.look {
                // Each project has a face of its own. One for all would change its clothes on the way to the next.
                Face(look, mood: title.mood, size: place == .page ? BarName.face : Kit.pick(32, pad: 32, mac: 30)).id(title.project)
            }
            if plain {
                ViewThatFits(in: .horizontal) {
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        whole
                        below
                    }
                    name
                }
            } else {
                VStack(alignment: place == .page && title.look == nil ? .center : .leading, spacing: 0) {
                    name
                    below
                }
            }
        }
        .lineLimit(1)
        .padding(.leading, plain ? 0 : title.look != nil ? Kit.pick(6, pad: 6, mac: 5) : side)
        .padding(.trailing, plain ? 0 : side)
        .frame(height: high)
    }

    /// What stands behind the name goes before the name itself is cut.
    private var name: some View {
        ViewThatFits(in: .horizontal) {
            whole
            called
        }
    }

    private var whole: some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            called
            if !title.extra.isEmpty {
                Text(title.extra)
                    .font(.role(.small))
                    .monospacedDigit()
                    .foregroundStyle(Theme.text2)
                    .contentTransition(.numericText())
                    .fixedSize()
                    .transition(.opacity)
            }
        }
        .transaction(value: title.name) { $0.animation = nil }
        .animation(.settle, value: title.extra)
    }

    private var called: some View { Text(title.name).font(.role(.body, .semibold)).foregroundStyle(Theme.text) }

    private var below: some View {
        Group { if connecting, place == .page { Text("Connecting") } else { line } }
            .font(.role(.small))
            .foregroundStyle(Theme.text2)
            .monospacedDigit()
    }
}

private struct OnGlass: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View { if on { content.floats(in: .capsule, firm: true) } else { content } }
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
                configuration.label
                    .background(over ? Theme.hover : .clear, in: .capsule)
                    .scaleEffect(down ? 0.98 : 1)
                    .floats(in: .capsule, touch: true, firm: true)
                    .onHover { over = $0 && Kit.pointer }
            } else {
                configuration.label
                    .background { Capsule().fill(over ? Theme.hover : .clear).padding(.horizontal, -8) }
                    .scaleEffect(down ? 0.98 : 1)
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
