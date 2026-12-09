#if os(iOS)
    import UIKit
#endif

enum Keyboard {
    @MainActor
    static func hide() {
        #if os(iOS)
            UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
        #endif
    }
}
