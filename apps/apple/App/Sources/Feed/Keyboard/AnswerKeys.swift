import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

#if os(iOS)
    import GameController
    import UIKit
#else
    import AppKit
#endif

/// Keys 1 to 9 answer the newest open question on screen while the focus is not in a text field (prototype "Answer
/// with a number"). Each panel that shows an open question says so here; a key press names the panel and its option.
@MainActor
@Observable
final class AnswerKeys {
    static let shared = AnswerKeys()

    struct Press: Equatable {
        let ask: String
        let option: Int
        let nonce = UUID()
    }

    /// The open questions on screen, by the panel that shows each (a question can show in the chat and its thread).
    private var shown: [UUID: OpenAsk] = [:]
    private(set) var pressed: Press?
    /// The Mac always has a keyboard; an iPad has one while a hardware keyboard is connected.
    private(set) var keyboard = true
    @ObservationIgnored private var watch: [Any] = []

    var target: OpenAsk? { AnswerKey.target(Array(shown.values)) }

    private init() {
        #if os(macOS)
            watch.append(
                NSEvent.addLocalMonitorForEvents(matching: .keyDown) { e in
                    let used = MainActor.assumeIsolated { AnswerKeys.shared.handle(e) }
                    return used ? nil : e
                } as Any)
        #else
            keyboard = GCKeyboard.coalesced != nil
            for name in [Notification.Name.GCKeyboardDidConnect, .GCKeyboardDidDisconnect] {
                watch.append(
                    NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { _ in
                        MainActor.assumeIsolated { AnswerKeys.shared.keyboard = GCKeyboard.coalesced != nil }
                    })
            }
        #endif
    }

    func show(_ panel: UUID, _ ask: OpenAsk) { if shown[panel] != ask { shown[panel] = ask } }

    func hide(_ panel: UUID) { if shown[panel] != nil { shown[panel] = nil } }

    /// A key pressed: true when it answered.
    func key(_ c: Character, inText: Bool) -> Bool {
        guard let t = target, let o = AnswerKey.option(c, inText: inText, options: t.options) else { return false }
        pressed = Press(ask: t.id, option: o)
        return true
    }

    #if os(macOS)
        /// Plain keys in the main window, never over a sheet: the field editor of any text field is an `NSText`.
        private func handle(_ e: NSEvent) -> Bool {
            let mods = e.modifierFlags.intersection([.command, .control, .option, .shift])
            guard mods.isEmpty, !e.isARepeat, let w = e.window, w.attachedSheet == nil, !w.isSheet,
                let c = e.charactersIgnoringModifiers?.first
            else { return false }
            return key(c, inText: w.firstResponder is NSText)
        }
    #endif
}

extension View {
    /// An open question's panel: the number keys may answer it while it shows. `pick` takes the option, as a tap does.
    func answerKeys(_ ask: OpenAsk, on: Bool, pick: @escaping (Int) -> Void) -> some View {
        modifier(AnswerKeysHere(ask: ask, on: on, pick: pick))
    }
}

private struct AnswerKeysHere: ViewModifier {
    let ask: OpenAsk
    let on: Bool
    let pick: (Int) -> Void
    @State private var panel = UUID()
    @State private var visible = true

    func body(content: Content) -> some View {
        let keys = AnswerKeys.shared
        content
            .onAppear { update(visible: true) }
            .onDisappear { keys.hide(panel) }
            .onScrollVisibilityChange(threshold: 0.3) { update(visible: $0) }
            .onChange(of: ask) { _, _ in update(visible: visible) }
            .onChange(of: on) { _, _ in update(visible: visible) }
            .onChange(of: keys.pressed) { _, p in
                guard let p, p.ask == ask.id, on else { return }
                pick(p.option)
            }
            #if os(iOS)
                .background { if on, keys.target?.id == ask.id { DigitKeys(options: ask.options) } }
            #endif
    }

    private func update(visible: Bool) {
        self.visible = visible
        if on, visible { AnswerKeys.shared.show(panel, ask) } else { AnswerKeys.shared.hide(panel) }
    }
}

#if os(iOS)
    /// UIKit hands a plain key to a focused text field before a key command, so these fire only outside one; should
    /// one fire inside a field, the digit is typed there.
    private struct DigitKeys: View {
        let options: Int

        var body: some View {
            ForEach(1...max(1, min(9, options)), id: \.self) { n in
                Button("") {
                    let typing = Responder.current() as? UIKeyInput
                    if !AnswerKeys.shared.key(Character("\(n)"), inText: typing != nil) { typing?.insertText("\(n)") }
                }
                .keyboardShortcut(KeyEquivalent(Character("\(n)")), modifiers: [])
                .opacity(0)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
            }
        }
    }

    /// The first responder, found by sending an action to it.
    private enum Responder {
        static func current() -> UIResponder? {
            UIResponder.firstFound = nil
            UIApplication.shared.sendAction(#selector(UIResponder.reportFirst), to: nil, from: nil, for: nil)
            return UIResponder.firstFound
        }
    }

    extension UIResponder {
        fileprivate static weak var firstFound: UIResponder?

        @objc fileprivate func reportFirst() { UIResponder.firstFound = self }
    }
#endif

/// An option's number at its trailing edge, in the tertiary text color, while the keys can answer it.
struct OptionKey: View {
    let label: String
    var onAccent = false

    var body: some View {
        Text(label)
            .font(.scaled(size: 16))
            .monospacedDigit()
            .foregroundStyle(onAccent ? Theme.onAccent.opacity(0.6) : Theme.text3)
            .padding(.top, 3)
            .accessibilityHidden(true)
    }
}
