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
    /// What its last notice said. A view that changes with the keyboard keeps a state of its own with `hearsKeyboard`.
    @MainActor static var up: Bool {
        #if os(iOS)
            KeyboardWatch.shared.up
        #else
            false
        #endif
    }

    /// How much of the window it covers.
    @MainActor static var high: CGFloat {
        #if os(iOS)
            KeyboardWatch.shared.high
        #else
            0
        #endif
    }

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
    /// Whether the software keyboard is up, watched once for the app's life: the feed that replaces an empty chat is
    /// made while the keyboard is already up, and would start out believing it down.
    @MainActor
    final class KeyboardWatch {
        static let shared = KeyboardWatch()

        private(set) var up = false
        private(set) var inPage = false
        private(set) var high: CGFloat = 0
        private var watch: [Any] = []

        private init() {
            for (name, shown) in [(UIResponder.keyboardWillShowNotification, true), (UIResponder.keyboardWillHideNotification, false)] {
                watch.append(
                    NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { note in
                        let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect
                        MainActor.assumeIsolated {
                            Self.shared.up = shown
                            Self.shared.inPage = shown && Responder.inPage
                            Self.shared.high = shown ? Self.covers(end) : 0
                        }
                    })
            }
        }

        private static func covers(_ end: CGRect?) -> CGFloat {
            let window = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }.first
            guard let end, let window, let screen = window.windowScene?.screen else { return 0 }
            return max(0, window.bounds.maxY - window.convert(end, from: screen.coordinateSpace).minY)
        }
    }

    @MainActor
    enum Responder {
        static func current() -> UIResponder? {
            UIResponder.firstFound = nil
            UIApplication.shared.sendAction(#selector(UIResponder.reportFirst), to: nil, from: nil, for: nil)
            return UIResponder.firstFound
        }

        /// The field you write in now.
        static var writing: UIResponder? {
            let now = current()
            return now is UITextInput ? now : nil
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

extension View {
    func hearsKeyboard(_ up: Binding<Bool>, inPage: Bool = false) -> some View { modifier(HearsKeyboard(up: up, inPage: inPage)) }
}

/// A view's own word on the software keyboard, kept by the keyboard's notices. A notice can come in the middle of an
/// update of the page: read from an object that all views observe, some of them never heard of it. So each looks once
/// more when that update is over.
private struct HearsKeyboard: ViewModifier {
    @Binding var up: Bool
    let inPage: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            let center = NotificationCenter.default
            content
                .onAppear { up = said }
                .onReceive(center.publisher(for: UIResponder.keyboardWillShowNotification)) { _ in hears(!inPage || Responder.inPage) }
                .onReceive(center.publisher(for: UIResponder.keyboardWillHideNotification)) { _ in hears(false) }
        #else
            content
        #endif
    }

    private var said: Bool { inPage ? Keyboard.inPage : Keyboard.up }

    private func hears(_ now: Bool) {
        up = now
        Task { up = said }
    }
}

/// A touch outside the message box puts the software keyboard away. Alone, it does nothing else: while the keyboard
/// is up a clear layer lies over this view and takes the touch, and a scroll view around it still scrolls. Not alone
/// (a header, the space around a feed), what is touched still acts.
struct TouchClosesKeyboard: ViewModifier {
    var alone = true
    @State private var up = Keyboard.up

    func body(content: Content) -> some View {
        #if os(iOS)
            if alone {
                content
                    .overlay {
                        if up { Color.clear.contentShape(Rectangle()).onTapGesture(perform: Keyboard.hide).accessibilityHidden(true) }
                    }
                    .hearsKeyboard($up)
            } else {
                content.simultaneousGesture(TapGesture().onEnded { if Keyboard.up { Keyboard.hide() } })
            }
        #else
            content
        #endif
    }
}
