import DesignSystem
import Mochi
import SwiftUI

struct BarTitle<Line: View>: View {
    @Environment(\.connecting) private var connecting
    @Environment(\.barHost) private var host
    @Environment(\.titleRoom) private var room
    @Environment(\.ground) private var ground
    let title: BarName
    let place: BarPlace
    let action: (() -> Void)?
    let line: Line

    /// Over a page of a Mac everything stands in one row, and in a pane that floats, whose edge is near above. Another pane
    /// and a window of its own have less room.
    private var row: Bool { Kit.pointer && (place == .page ? host == .column : ground == .float) }
    private var glass: Bool { !Kit.pointer && (!title.name.isEmpty || title.look != nil || title.field != nil) }
    private var high: CGFloat { Kit.pick(44, pad: 44, mac: 36) }
    private var side: CGFloat { Kit.pick(18, pad: 17, mac: BarLine.lead) }
    private var lone: Bool { title.look == nil && Line.self == EmptyView.self }

    var body: some View {
        if let field = title.field {
            field.padding(.horizontal, side).frame(height: high).modifier(capsule).frame(maxWidth: room, alignment: .leading)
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
            words.modifier(capsule).accessibilityElement(children: .combine).accessibilityAddTraits(.isHeader).accessibilityIdentifier(title.id)
        }
    }

    private var capsule: OnGlass<Capsule> { OnGlass(on: glass, shape: Capsule(), firm: true) }

    private var words: some View { AtMost(room) { all }.contentShape(Capsule()) }

    private var all: some View {
        HStack(spacing: Kit.pointer && !row ? 10 : 9) {
            if let look = title.look {
                // Each project has a face of its own. One for all would change its clothes on the way to the next.
                Face(look, mood: title.mood, size: place == .page ? BarName.face : Kit.pick(32, pad: 32, mac: 28)).id(title.project)
            }
            if row {
                name.layoutPriority(1)
                below
                if title.project != nil {
                    Image(systemName: "ellipsis").font(.system(size: 14, weight: .medium)).foregroundStyle(Theme.text2).padding(.leading, 2).accessibilityHidden(true)
                }
            } else {
                VStack(alignment: .leading, spacing: 0) {
                    name
                    below
                }
            }
        }
        .lineLimit(1)
        .padding(.leading, title.look != nil && !row ? 6 : side)
        .padding(.trailing, side)
        .frame(height: high)
    }

    private var name: some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            Text(title.name).font(place == .page && (row || lone) ? .role(.name) : .role(.body, .semibold)).foregroundStyle(Theme.text).layoutPriority(1)
            if !title.extra.isEmpty {
                Text(title.extra)
                    .font(.role(Kit.pointer ? .sub : .small))
                    .monospacedDigit()
                    .foregroundStyle(Kit.pointer ? Theme.text3 : Theme.text2)
                    .contentTransition(.numericText())
                    .fixedSize()
                    .transition(.opacity)
            }
        }
        .transaction(value: title.name) { $0.animation = nil }
        .animation(.settle, value: title.extra)
    }

    private var below: some View {
        Group { if connecting, place == .page { Text("Connecting") } else { line } }
            .font(.role(Kit.pointer ? .sub : .small))
            .foregroundStyle(Theme.text2)
            .monospacedDigit()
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
                configuration.label.scaleEffect(down ? 0.98 : 1).floats(in: .capsule, touch: true, firm: true)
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
