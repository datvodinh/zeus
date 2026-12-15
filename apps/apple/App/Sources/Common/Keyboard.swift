import SwiftUI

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

/// A touch outside the message box puts the software keyboard away (design system 67). Alone, it does nothing else:
/// while the keyboard is up what is under this view stands down, and a scroll view around it still scrolls. Not
/// alone (a header, the space around a feed), what is touched still acts.
struct TouchClosesKeyboard: ViewModifier {
    var alone = true
    #if os(iOS)
        @State private var up = false
    #endif

    func body(content: Content) -> some View {
        #if os(iOS)
            Group {
                if alone {
                    content.highPriorityGesture(TapGesture().onEnded { Keyboard.hide() }, including: up ? .gesture : .subviews)
                } else {
                    content.simultaneousGesture(TapGesture().onEnded { if up { Keyboard.hide() } })
                }
            }
            .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillShowNotification)) { _ in up = true }
            .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillHideNotification)) { _ in up = false }
        #else
            content
        #endif
    }
}
