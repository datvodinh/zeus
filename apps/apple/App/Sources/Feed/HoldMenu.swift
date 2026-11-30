import ClientKit
import CoreFFI
import Observation
import DesignSystem
import SwiftUI

/// Lets a message be held for the hold menu: measures where it sits and lifts it on a long press.
struct Holdable: ViewModifier {
    @Environment(\.holdLayer) private var layer
    let ref: MessageRef?
    let marks: MarksVm?
    /// Where the message sits, kept outside the view's state: it changes on every frame of a scroll, and nothing
    /// draws from it until the message is held.
    @State private var place = Place()

    func body(content: Content) -> some View {
        if let ref {
            let actions = MessageActions.shared
            content
                .onGeometryChange(for: CGRect.self) {
                    $0.frame(in: .global)
                } action: { [place] in
                    place.frame = $0
                    if actions.held?.id == ref.id { actions.heldFrame = $0 }
                }
                .opacity(actions.held?.id == ref.id ? 0 : actions.editing?.id == ref.id ? 0.55 : 1)
                .simultaneousGesture(LongPressGesture(minimumDuration: 0.4).onEnded { [place] _ in actions.hold(ref, frame: place.frame, marks: marks, in: layer) })
                #if os(iOS)
                    .sensoryFeedback(.impact(weight: .medium), trigger: actions.held?.id == ref.id) { _, now in now }
                #endif
                .accessibilityAction(named: "Message actions") { [place] in actions.hold(ref, frame: place.frame, marks: marks, in: layer) }
        } else {
            content
        }
    }
}

/// A held message's frame, in a box that a view can write to without being drawn again.
final class Place {
    var frame = CGRect.zero
}

extension View {
    func holdable(_ ref: MessageRef?, marks: MarksVm?) -> some View { modifier(Holdable(ref: ref, marks: marks)) }

    /// Messages that can be held here, and which layer draws their menu ("chat" or "thread").
    func holdHost(layer: String, project: String) -> some View {
        modifier(HoldHost(layer: layer, project: project))
    }

    /// Where a held message and its menu draw: over the whole window for the chat (nav row, status line and input bar
    /// included), over the whole sheet for a thread.
    func holdLayer(_ layer: String) -> some View { modifier(HoldLayer(layer: layer)) }
}

extension EnvironmentValues {
    @Entry var holdLayer = "chat"
}

/// Tells the messages under it where they are held, and hosts the forward sheet.
struct HoldHost: ViewModifier {
    let layer: String
    let project: String

    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content
            .environment(\.holdLayer, layer)
            .sheet(item: Binding(get: { actions.forwarding }, set: { actions.forwarding = $0 })) { m in
                ForwardSheet(ref: m, project: project)
            }
    }
}

/// Draws the held message over one dim with its menu (design system 45).
struct HoldLayer: ViewModifier {
    let layer: String

    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content
            .overlay {
                if let m = actions.held, actions.heldIn == layer {
                    GeometryReader { g in
                        let origin = g.frame(in: .global).origin
                        HoldMenu(
                            ref: m, frame: actions.heldFrame.offsetBy(dx: -origin.x, dy: -origin.y), marks: actions.heldMarks,
                            top: max(g.safeAreaInsets.top, 54))
                    }
                    .ignoresSafeArea()
                    .transition(.opacity)
                }
            }
    }
}

struct HoldMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let ref: MessageRef
    let frame: CGRect
    let marks: MarksVm?
    var top: CGFloat = 0

    private let width: CGFloat = 272

    var body: some View {
        GeometryReader { g in
            let rows = ref.mine ? 5 : 4
            let height = 60 + CGFloat(rows) * 52 + 6
            let above = frame.minY - 10 - height >= top + 8
            let below = frame.maxY + 10 + height <= g.size.height - 8
            let y: CGFloat = above ? frame.minY - 10 - height : below ? frame.maxY + 10 : max(8, g.size.height - height - 8)
            let x = ref.mine ? min(frame.maxX, g.size.width - 4) - width : max(4, frame.minX)
            ZStack(alignment: .topLeading) {
                Dim()
                    .ignoresSafeArea()
                    .contentShape(Rectangle())
                    .onTapGesture { MessageActions.shared.release() }
                    .accessibilityHidden(true)
                lifted
                    .frame(width: frame.width, height: frame.height, alignment: .topLeading)
                    .offset(x: frame.minX, y: frame.minY)
                    .allowsHitTesting(false)
                menu(flipped: !above)
                    .frame(width: width)
                    .offset(x: x, y: y)
            }
        }
        .region("hold-menu")
    }

    @ViewBuilder
    private var lifted: some View {
        if ref.mine {
            YouBubble(text: ref.text)
        } else {
            Text(Prose.plain(ref.text))
                .font(.scaled(size: 21))
                .lineSpacing(6)
                .foregroundStyle(Theme.text)
                .fixedSize(horizontal: false, vertical: true)
                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2).padding(-12))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
    }

    private func menu(flipped: Bool) -> some View {
        VStack(spacing: 0) {
            if flipped {
                emoji
                actions(reversed: true)
            } else {
                actions(reversed: false)
                emoji
            }
        }
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .glassEffect(.regular.interactive(), in: .rect(cornerRadius: 22))
        .transition(.scale(scale: 0.9, anchor: ref.mine ? .bottomTrailing : .bottomLeading).combined(with: .opacity))
    }

    private var emoji: some View {
        HStack(spacing: 0) {
            ForEach(MessageActions.reactions, id: \.self) { e in
                let given = marks?.given(e) ?? false
                Button {
                    MessageActions.shared.react(ref, e, on: !given, model: model)
                    MessageActions.shared.release()
                } label: {
                    Text(verbatim: e).font(.system(size: 30))
                        .frame(width: 44, height: 44)
                        .background { if given { Circle().fill(Color.white.opacity(0.16)).frame(width: 40, height: 40) } }
                }
                .buttonStyle(.plain)
                .frame(maxWidth: .infinity)
                .accessibilityLabel(given ? "Take back \(e)" : "React \(e)")
                .accessibilityIdentifier("react-\(MessageActions.reactions.firstIndex(of: e) ?? 0)")
            }
        }
        #if os(iOS)
            .sensoryFeedback(.selection, trigger: marks?.chips.map(\.emoji) ?? [])
        #endif
        .padding(.horizontal, 8)
        .frame(height: 60)
        .background(Color.black.opacity(0.12))
    }

    @ViewBuilder
    private func actions(reversed: Bool) -> some View {
        let all = rows
        let list = reversed ? Array(all.reversed()) : all
        ForEach(Array(list.enumerated()), id: \.offset) { _, r in
            if r.band {
                Color.black.opacity(0.18).frame(height: 6)
            } else {
                Button(role: r.destructive ? .destructive : nil) {
                    MessageActions.shared.release()
                    r.action()
                } label: {
                    HStack(spacing: 12) {
                        Image(systemName: r.glyph).font(.system(size: 20, weight: .regular)).imageScale(.medium).frame(width: 24)
                        Text(r.label).font(.scaled(size: 19))
                        Spacer(minLength: 0)
                    }
                    .foregroundStyle(r.destructive ? Theme.danger : Theme.text)
                    .padding(.leading, 16)
                    .frame(height: 52)
                    .contentShape(Rectangle())
                }
                .buttonStyle(RowPress())
                .accessibilityIdentifier(r.id)
            }
        }
    }

    private struct RowPress: ButtonStyle {
        func makeBody(configuration: Configuration) -> some View {
            configuration.label.background(configuration.isPressed ? Color.white.opacity(0.1) : Color.clear)
        }
    }

    private struct Row {
        var glyph = ""
        var label = ""
        var id = ""
        var destructive = false
        var band = false
        var action: () -> Void = {}
    }

    /// From the far end to the message: Delete, the band, Edit, Copy, Forward, Reply.
    private var rows: [Row] {
        let a = MessageActions.shared
        var out = [Row(glyph: "trash", label: "Delete", id: "message-delete", destructive: true) { a.delete(ref, model: model) }, Row(band: true)]
        if ref.mine {
            out.append(
                Row(glyph: "pencil", label: "Edit", id: "message-edit") {
                    a.edit(ref); nav.focusComposer += 1
                })
        }
        out.append(
            Row(glyph: "document.on.document", label: "Copy", id: "message-copy") {
                #if os(iOS)
                    UIPasteboard.general.string = Prose.plain(ref.text)
                #else
                    NSPasteboard.general.clearContents()
                    NSPasteboard.general.setString(Prose.plain(ref.text), forType: .string)
                #endif
            })
        out.append(Row(glyph: "arrowshape.turn.up.right", label: "Forward", id: "message-forward") { a.forwarding = ref })
        out.append(
            Row(glyph: "arrowshape.turn.up.left", label: "Reply", id: "message-reply") {
                a.reply(ref); nav.focusComposer += 1
            })
        return out
    }
}
