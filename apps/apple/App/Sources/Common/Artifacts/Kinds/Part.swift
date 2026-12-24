import DesignSystem
import SwiftUI

struct Parts {
    var comment: ((_ anchor: String, _ label: String) -> Void)?
    var pin: (_ anchor: String, _ label: String, _ over: Bool) -> AnyView? = { _, _, _ in nil }
    var talk: (_ anchor: String) -> AnyView? = { _ in nil }
    var close: () -> Void = {}
}

struct Part<Content: View>: View {
    let parts: Parts
    let anchor: String
    let label: String
    var at = Alignment.topTrailing
    var shift = CGSize.zero
    @ViewBuilder let content: Content
    @State private var over = false

    var body: some View {
        let talk = anchor.isEmpty ? nil : parts.talk(anchor)
        held
            .overlay(alignment: at) {
                if !anchor.isEmpty, let pin = parts.pin(anchor, label, over || talk != nil) { pin.offset(shift) }
            }
            .popover(
                isPresented: Binding(get: { talk != nil }, set: { if !$0 { parts.close() } }),
                attachmentAnchor: .point(at == .trailing ? .trailing : .topTrailing)
            ) { talk }
            .onHover { over = $0 }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("artifact-block")
    }

    @ViewBuilder private var held: some View {
        if let comment = parts.comment, !anchor.isEmpty {
            content.contextMenu {
                Button("Comment") { comment(anchor, label) }.accessibilityIdentifier("hold-comment")
            }
        } else {
            content
        }
    }
}
