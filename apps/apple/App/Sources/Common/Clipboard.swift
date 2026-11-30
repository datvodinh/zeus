#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

enum Clipboard {
    static func copy(_ s: String) {
        #if os(iOS)
            UIPasteboard.general.string = s
        #else
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(s, forType: .string)
        #endif
    }
}
