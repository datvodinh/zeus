import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Acts: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav: Nav?
    @Environment(\.ground) private var ground
    @Environment(\.slim) private var slim
    let m: MessageRef
    let marks: MarksVm?
    var post: Outbox.Item?
    let at: Hangs.Corner

    @ViewBuilder func body(content: Content) -> some View {
        if without("acts") {
            content.frame(maxWidth: .infinity, alignment: at == .mine ? .trailing : .leading)
        } else {
            whole(content)
        }
    }

    @ViewBuilder private func whole(_ content: Content) -> some View {
        let radius = at == .plain ? 14 : Kit.now.radius.card
        let bleed: CGFloat = at == .plain ? 8 : 0
        let shown = content.frame(maxWidth: at == .mine || Kit.wide ? nil : .infinity, alignment: .leading)
        let held =
            shown
            .padding(bleed)
            .background { if bleed > 0, ground != .pane { Theme.rounded(radius).fill(ground.back) } }
            .previewShape(Theme.rounded(radius))
            .modifier(TrialMenu(menu: { menu }))
            .padding(-bleed)
        let sided = TrialSided(edge: at == .mine ? .trailing : .leading, most: most, part: part, less: less) {
            held.modifier(Tools(m: m, marks: marks, on: post == nil && nav != nil, at: at))
                .modifier(TrialHangs(m: m, marks: marks, at: at))
        }
        if post == nil { sided.modifier(SwipeReply(m: m)) } else { sided }
    }

    private var most: CGFloat { at == .mine && !Kit.wide ? 312 : .infinity }
    private var part: CGFloat { at == .mine ? Kit.wide ? 0.72 : 0.88 : 1 }
    private var less: CGFloat { at == .card && Kit.wide && !slim ? 118 : 0 }

    @ViewBuilder private var menu: some View {
        if let post {
            if post.state == .failed { PostMenu(post: post, client: model.client, nav: nav) }
        } else if !m.text.isEmpty {
            MessageMenu(m: m, marks: marks, model: model, nav: nav)
        }
    }
}

private struct TrialMenu<Items: View>: ViewModifier {
    @ViewBuilder let menu: () -> Items

    func body(content: Content) -> some View { if without("menu") { content } else { content.contextMenu { menu() } } }
}

private struct TrialHangs: ViewModifier {
    let m: MessageRef
    let marks: MarksVm?
    let at: Hangs.Corner

    func body(content: Content) -> some View { if without("hangs") { content } else { content.modifier(Hangs(m: m, marks: marks, at: at)) } }
}

private struct TrialSided<Content: View>: View {
    let edge: HorizontalEdge
    let most: CGFloat
    let part: CGFloat
    let less: CGFloat
    @ViewBuilder let content: Content

    var body: some View {
        if without("sided") {
            content.frame(maxWidth: 640, alignment: edge == .trailing ? .trailing : .leading)
                .frame(maxWidth: .infinity, alignment: edge == .trailing ? .trailing : .leading)
        } else {
            Sided(edge, most: most, part: part, less: less) { content }
        }
    }
}
