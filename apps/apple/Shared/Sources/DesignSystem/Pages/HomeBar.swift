import SwiftUI

#if os(iOS)
    import UIKit
#endif

@MainActor
public enum HomeBar {
    public static var high: CGFloat {
        #if os(iOS)
            let windows = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }
            return windows.first?.safeAreaInsets.bottom ?? 34
        #else
            return 0
        #endif
    }
}
