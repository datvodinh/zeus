import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Acts: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav: Nav?
    @Environment(\.ground) private var ground
    let m: MessageRef
    let marks: MarksVm?
    var post: Outbox.Item?
    let at: Hangs.Corner

    func body(content: Content) -> some View {
        let radius = at == .plain ? 14 : Kit.now.radius.card
        let bleed: CGFloat = at == .plain ? 8 : 0
        let shown = content.frame(maxWidth: at == .mine || Kit.wide ? nil : .infinity, alignment: .leading)
        let held =
            shown
            .padding(bleed)
            .background { if bleed > 0 { Theme.rounded(radius).fill(ground.back) } }
            .preview(Theme.rounded(radius))
            .contextMenu { menu }
            .padding(-bleed)
        let sided = Sided(at == .mine ? .trailing : .leading, most: most, part: part, less: less) {
            held.modifier(Tools(m: m, marks: marks, on: post == nil && at != .plain && nav != nil, mine: at == .mine))
                .modifier(Hangs(m: m, marks: marks, at: at))
        }
        if post == nil { sided.modifier(SwipeReply(m: m)) } else { sided }
    }

    private var pane: Bool { ground == .pane }
    private var most: CGFloat { at == .mine && !Kit.wide ? 312 : .infinity }
    private var part: CGFloat { at == .mine ? Kit.wide ? 0.72 : 0.88 : 1 }
    private var less: CGFloat { at == .card && Kit.wide && !pane ? 118 : 0 }

    @ViewBuilder private var menu: some View {
        if let post {
            if post.state == .failed { PostMenu(post: post, client: model.client, nav: nav) }
        } else if !m.text.isEmpty {
            MessageMenu(m: m, marks: marks, model: model, nav: nav)
        }
    }
}

extension View {
    fileprivate func preview(_ shape: some Shape) -> some View {
        #if os(iOS)
            contentShape(.contextMenuPreview, shape)
        #else
            self
        #endif
    }
}
