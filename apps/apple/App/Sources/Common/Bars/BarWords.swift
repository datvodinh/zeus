import DesignSystem
import SwiftUI

struct BarWords: ViewModifier {
    @Environment(\.barPlace) private var place
    let name: String

    func body(content: Content) -> some View {
        #if os(macOS)
            if place == .page, !Try.off("wintitle") { content.navigationTitle(name) } else { content }
        #else
            content.navigationTitle(name)
        #endif
    }
}
