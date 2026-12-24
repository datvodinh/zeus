import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct HoldsThread: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let t: ThreadVm
    var asked = false
    var inChat = false
    @State private var wide: CGFloat = 370

    func body(content: Content) -> some View {
        content
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: {
                wide = $0
            }
            .contextMenu {
                ThreadMenu(id: t.id, state: t.state, model: model, nav: nav)
            } preview: {
                ThreadRow(t: t, asked: asked, inChat: inChat, bare: false)
                    .frame(width: inChat || Kit.wide ? wide : wide - 32)
                    .background(Theme.bg2)
                    .contentShape(.contextMenuPreview, Theme.rounded(Kit.now.radius.card))
                    .environment(client)
                    .environment(model)
                    .environment(nav)
            }
    }
}
