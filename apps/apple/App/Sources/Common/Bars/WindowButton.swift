import DesignSystem
import SwiftUI

struct WindowButton: View {
    @Environment(Nav.self) private var nav
    let page: FullPage
    let id: String

    var body: some View {
        let words = Kit.pointer ? "Open in New Window" : "Full Screen"
        Button {
            nav.full = page
        } label: {
            Image(systemName: Kit.pointer ? "macwindow.on.rectangle" : "arrow.up.left.and.arrow.down.right")
        }
        .help(words)
        .accessibilityLabel(words)
        .accessibilityIdentifier(id)
    }
}
