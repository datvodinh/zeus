import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The Mac's actions on the message under the pointer (design system 06, The desk's pointer): React, Reply, Copy and
/// More at its top trailing corner. They are what a right-click offers, one click away; a touch screen keeps the hold.
struct HoverActions: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let ref: MessageRef?
    let marks: MarksVm?
    @State private var hovered = false

    /// How far the bar stands above its message; the pointer keeps the bar while it crosses that gap.
    private static let lift: CGFloat = 20

    func body(content: Content) -> some View {
        if DeskLook.pointer, let ref {
            content
                .frame(maxWidth: .infinity, alignment: ref.mine ? .trailing : .leading)
                .padding(.top, Self.lift)
                .overlay(alignment: .topTrailing) {
                    if hovered { bar(ref).transition(.opacity) }
                }
                .onHover { hovered = $0 }
                .padding(.top, -Self.lift)
                .animation(.fade, value: hovered)
        } else {
            content
        }
    }

    private func bar(_ ref: MessageRef) -> some View {
        let a = MessageActions.shared
        return HStack(spacing: 0) {
            Menu {
                MessageMenuItems.reactions(ref, marks: marks, model: model)
            } label: {
                glyph("face.smiling")
            }
            .menuStyle(.button).buttonStyle(.plain).menuIndicator(.hidden)
            .help("React")
            .accessibilityLabel("React")
            .accessibilityIdentifier("hover-react")
            Button {
                a.reply(ref)
                nav.focusComposer += 1
            } label: {
                glyph("arrowshape.turn.up.left")
            }
            .buttonStyle(.plain)
            .help("Reply")
            .accessibilityLabel("Reply")
            .accessibilityIdentifier("hover-reply")
            Button {
                Clipboard.copy(Prose.plain(ref.text))
            } label: {
                glyph("document.on.document")
            }
            .buttonStyle(.plain)
            .help("Copy")
            .accessibilityLabel("Copy")
            .accessibilityIdentifier("hover-copy")
            Menu {
                MessageMenuItems.all(ref, marks: marks, model: model, nav: nav)
            } label: {
                glyph("ellipsis")
            }
            .menuStyle(.button).buttonStyle(.plain).menuIndicator(.hidden)
            .help("More")
            .accessibilityLabel("More")
            .accessibilityIdentifier("hover-more")
        }
        .padding(2)
        .background(RoundedRectangle(cornerRadius: DeskLook.rowRadius, style: .continuous).fill(Theme.bg2))
        .overlay(RoundedRectangle(cornerRadius: DeskLook.rowRadius, style: .continuous).strokeBorder(Theme.overlay(0.12), lineWidth: 1))
        .shadow(color: Theme.shadow.opacity(0.12), radius: 6, y: 2)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("hover-actions")
    }

    private func glyph(_ symbol: String) -> some View {
        Image(systemName: symbol)
            .font(.mac(size: 12, weight: .medium))
            .foregroundStyle(Theme.text2)
            .frame(width: 26, height: 24)
            .contentShape(Rectangle())
    }
}

extension View {
    /// A message the Mac's pointer acts on: its hover actions, beside what `messageMenu` or `holdable` gives a right-click.
    func hoverActions(_ ref: MessageRef?, marks: MarksVm?) -> some View { modifier(HoverActions(ref: ref, marks: marks)) }
}

/// What a message's menu lists (design system 45): the reactions, then Reply, Copy, Forward, Edit and Delete. Here so
/// the right-click menu and the hover actions' More are the same list.
@MainActor
enum MessageMenuItems {
    @ViewBuilder
    static func reactions(_ ref: MessageRef, marks: MarksVm?, model: AppModel) -> some View {
        ForEach(MessageActions.reactions, id: \.self) { e in
            let given = marks?.given(e) ?? false
            Button {
                MessageActions.shared.react(ref, e, on: !given, model: model)
            } label: {
                Text(verbatim: e)
            }
            .menuActionDismissBehavior(.enabled)
        }
    }

    @ViewBuilder
    static func all(_ ref: MessageRef, marks: MarksVm?, model: AppModel, nav: Nav) -> some View {
        let a = MessageActions.shared
        ControlGroup {
            reactions(ref, marks: marks, model: model)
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
