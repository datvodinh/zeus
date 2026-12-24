import SwiftUI

#if os(iOS)
    import UIKit
    import WebKit
#endif

extension View {
    func tapTypes(_ focused: FocusState<Bool>.Binding) -> some View {
        contentShape(Rectangle()).onTapGesture { focused.wrappedValue = true }
    }
}

enum Keyboard {
    @MainActor static var inPage: Bool {
        #if os(iOS)
            KeyboardWatch.shared.inPage
        #else
            false
        #endif
    }

    @MainActor
    static func hide() {
        #if os(iOS)
            UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
        #endif
    }
}

#if os(iOS)
    /// Whether the software keyboard is up, watched once for the app's life. A view's own state would not do: the
    /// feed that replaces an empty chat is made while the keyboard is already up, and would start out believing it down.
    @MainActor
    @Observable
    final class KeyboardWatch {
        static let shared = KeyboardWatch()

        private(set) var up = false
        private(set) var inPage = false
        @ObservationIgnored private var watch: [Any] = []

        private init() {
            for (name, shown) in [(UIResponder.keyboardWillShowNotification, true), (UIResponder.keyboardWillHideNotification, false)] {
                watch.append(
                    NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { _ in
                        MainActor.assumeIsolated {
                            Self.shared.up = shown
                            Self.shared.inPage = shown && Responder.inPage
                        }
                    })
            }
        }
    }

    @MainActor
    enum Responder {
        static func current() -> UIResponder? {
            UIResponder.firstFound = nil
            UIApplication.shared.sendAction(#selector(UIResponder.reportFirst), to: nil, from: nil, for: nil)
            return UIResponder.firstFound
        }

        static var inPage: Bool {
            var view = current() as? UIView
            while let now = view {
                if now is WKWebView { return true }
                view = now.superview
            }
            return false
        }
    }

    extension UIResponder {
        fileprivate static weak var firstFound: UIResponder?

        @objc fileprivate func reportFirst() { Self.firstFound = self }
    }
#endif

/// A touch outside the message box puts the software keyboard away (design system 67). Alone, it does nothing else:
/// while the keyboard is up what is under this view stands down, and a scroll view around it still scrolls. Not
/// alone (a header, the space around a feed), what is touched still acts.
struct TouchClosesKeyboard: ViewModifier {
    var alone = true

    func body(content: Content) -> some View {
        #if os(iOS)
            let up = KeyboardWatch.shared.up
            if alone {
                content.highPriorityGesture(TapGesture().onEnded { Keyboard.hide() }, including: up ? .gesture : .subviews)
            } else {
                content.simultaneousGesture(TapGesture().onEnded { if KeyboardWatch.shared.up { Keyboard.hide() } })
            }
        #else
            content
        #endif
    }
}
