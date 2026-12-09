import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Holding a message opens the system's menu over it (design system 45): the message lifts in place, the rest dims,
/// and the menu is Liquid Glass with the reactions in a row on top, then Reply, Copy, Forward, Edit and Delete.
struct MessageMenu: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.inSheet) private var inSheet
    let ref: MessageRef?
    let marks: MarksVm?
    var radius: CGFloat = Theme.R.bubble
    var bleed: CGFloat = 0

    func body(content: Content) -> some View {
        if let ref {
            let editing = MessageActions.shared.editing?.id == ref.id
            content
                .padding(bleed)
                .background { if bleed > 0 { RoundedRectangle(cornerRadius: radius, style: .continuous).fill(inSheet ? Theme.bg2 : Theme.bg) } }
                .previewShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
                .contextMenu { items(ref) }
                .padding(-bleed)
                .opacity(editing ? 0.55 : 1)
        } else {
            content
        }
    }

    @ViewBuilder
    private func items(_ ref: MessageRef) -> some View {
        let a = MessageActions.shared
        ControlGroup {
            ForEach(Array(MessageActions.reactions.enumerated()), id: \.offset) { i, e in
                let given = marks?.given(e) ?? false
                Button {
                    a.react(ref, e, on: !given, model: model)
                } label: {
                    Text(verbatim: e)
                }
                .accessibilityLabel(given ? "Take back \(e)" : "React \(e)")
                .accessibilityIdentifier("react-\(i)")
            }
        }
        .controlGroupStyle(.palette)
        Button {
            a.reply(ref)
            nav.focusComposer += 1
        } label: {
            Label("Reply", systemImage: "arrowshape.turn.up.left")
        }
        .accessibilityIdentifier("message-reply")
        Button {
            Clipboard.copy(Prose.plain(ref.text))
        } label: {
            Label("Copy", systemImage: "document.on.document")
        }
        .accessibilityIdentifier("message-copy")
        Button {
            a.forwarding = ref
        } label: {
            Label("Forward", systemImage: "arrowshape.turn.up.right")
        }
        .accessibilityIdentifier("message-forward")
        if ref.mine {
            Button {
                a.edit(ref)
                nav.focusComposer += 1
            } label: {
                Label("Edit", systemImage: "pencil")
            }
            .accessibilityIdentifier("message-edit")
        }
        Divider()
        Button(role: .destructive) {
            a.delete(ref, model: model)
        } label: {
            Label("Delete", systemImage: "trash")
        }
        .accessibilityIdentifier("message-delete")
    }
}

extension View {
    fileprivate func previewShape(_ shape: some Shape) -> some View {
        #if os(iOS)
            contentShape(.contextMenuPreview, shape)
        #else
            self
        #endif
    }

    /// A message in a bubble: the bubble itself lifts.
    func messageMenu(_ ref: MessageRef?, marks: MarksVm?) -> some View { modifier(MessageMenu(ref: ref, marks: marks)) }

    /// A message drawn on the page: it lifts on a plate of the page's own gray, 10 past its words.
    func holdable(_ ref: MessageRef?, marks: MarksVm?) -> some View {
        modifier(MessageMenu(ref: ref, marks: marks, radius: Theme.R.screen + 4, bleed: 10))
    }

    /// Messages that can be held here: hosts the forward sheet.
    func holdHost(project: String) -> some View {
        modifier(HoldHost(project: project))
    }
}

struct HoldHost: ViewModifier {
    let project: String

    func body(content: Content) -> some View {
        let actions = MessageActions.shared
        content
            .sheet(item: Binding(get: { actions.forwarding }, set: { actions.forwarding = $0 })) { m in
                ForwardSheet(ref: m, project: project)
            }
    }
}
