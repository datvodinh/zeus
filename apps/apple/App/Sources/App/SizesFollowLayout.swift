import ClientKit
import DesignSystem
import SwiftUI

/// Keeps the app's sizes with the window's layout (`Sizes` in `AppRules`): an iPad draws its desk at the Mac's sizes
/// and its compact width at the iPhone's. The Mac and the iPhone never change.
struct SizesFollowLayout: ViewModifier {
    #if os(iOS)
        @Environment(\.horizontalSizeClass) private var width
    #endif

    func body(content: Content) -> some View {
        #if os(iOS)
            let layout = AppLayout.of(mac: false, phone: UIDevice.current.userInterfaceIdiom == .phone, compactWidth: width == .compact)
            content.onChange(of: layout, initial: true) { _, now in
                TextScale.shared.scale = Sizes.of(now)
            }
        #else
            content
        #endif
    }
}
