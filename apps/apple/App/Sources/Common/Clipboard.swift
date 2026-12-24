import Foundation

#if os(iOS)
    import UIKit
    import UniformTypeIdentifiers
#else
    import AppKit
#endif

@MainActor
enum Clipboard {
    private static var secret: Int?

    static func copy(_ s: String) {
        #if os(iOS)
            UIPasteboard.general.string = s
        #else
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(s, forType: .string)
        #endif
    }

    static func copy(secret words: String) {
        #if os(iOS)
            UIPasteboard.general.setItems(
                [[UTType.utf8PlainText.identifier: words]],
                options: [.localOnly: true, .expirationDate: Date().addingTimeInterval(120)])
            secret = UIPasteboard.general.changeCount
        #else
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(words, forType: .string)
            NSPasteboard.general.setString("", forType: NSPasteboard.PasteboardType("org.nspasteboard.ConcealedType"))
            secret = NSPasteboard.general.changeCount
        #endif
    }

    static func clearSecret() {
        #if os(iOS)
            if UIPasteboard.general.changeCount == secret { UIPasteboard.general.items = [] }
        #else
            if NSPasteboard.general.changeCount == secret { NSPasteboard.general.clearContents() }
        #endif
        secret = nil
    }
}
