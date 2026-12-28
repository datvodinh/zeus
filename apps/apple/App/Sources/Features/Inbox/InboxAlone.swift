import DesignSystem
import Mochi
import SwiftUI

/// A sign-in, or a machine that wants to join. No chat asks for it, so its card stands in the middle of the page.
struct InboxAlone: View {
    let ask: ItemAsk

    var body: some View {
        VStack(spacing: 22) {
            Face(mood: .ready, size: Kit.pick(96, pad: 96, mac: 84), seat: .whole)
            ask.card(Kit.now.radius.ask).frame(maxWidth: Kit.pick(460, pad: 460, mac: 420))
        }
        .padding(24)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .ignoresSafeArea(.container, edges: Kit.pointer ? [] : .vertical)
    }
}
