import DesignSystem
import SwiftUI

struct BarWords: ViewModifier {
    @Environment(\.barPlace) private var place
    let name: String

    func body(content: Content) -> some View {
        #if os(macOS)
            if place == .page { content.navigationTitle(name) } else { content }
        #else
            content.navigationTitle(name)
        #endif
    }
}

#if os(macOS)
    struct DeskBarCenter: ToolbarContent {
        var body: some ToolbarContent {
            ToolbarItem(placement: .principal) { Color.clear.frame(width: 1, height: 1).accessibilityHidden(true) }
                .sharedBackgroundVisibility(.hidden)
        }
    }
#endif
