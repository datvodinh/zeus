import AppRules
import DesignSystem
import SwiftUI

#if os(iOS)
    import GameController
    import UIKit
#else
    import AppKit
#endif

@MainActor
@Observable
final class AnswerKeys {
    static let shared = AnswerKeys()

    struct Press: Equatable {
        let ask: String
        let key: AskKey
        let nonce = UUID()
    }

    private var shown: [UUID: OpenAsk] = [:]
    private(set) var pressed: Press?
    private(set) var keyboard = true
    @ObservationIgnored private var watch: [Any] = []

    var target: OpenAsk? { AnswerKey.target(Array(shown.values)) }

    private init() {
        #if os(macOS)
            watch.append(
                NSEvent.addLocalMonitorForEvents(matching: .keyDown) { e in
                    let used = MainActor.assumeIsolated { Self.shared.handle(e) }
                    return used ? nil : e
                } as Any)
        #else
            keyboard = GCKeyboard.coalesced != nil
            for name in [Notification.Name.GCKeyboardDidConnect, .GCKeyboardDidDisconnect] {
                watch.append(
                    NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { _ in
                        MainActor.assumeIsolated { Self.shared.keyboard = GCKeyboard.coalesced != nil }
                    })
            }
        #endif
    }

    func show(_ panel: UUID, _ ask: OpenAsk) { if shown[panel] != ask { shown[panel] = ask } }
    func hide(_ panel: UUID) { if shown[panel] != nil { shown[panel] = nil } }

    func key(_ c: Character, command: Bool = false, inText: Bool) -> Bool {
        guard let t = target, let key = AnswerKey.press(c, command: command, inText: inText, options: t.options) else { return false }
        pressed = Press(ask: t.id, key: key)
        return true
    }

    #if os(macOS)
        private func handle(_ e: NSEvent) -> Bool {
            let mods = e.modifierFlags.intersection([.command, .control, .option, .shift])
            guard mods.isEmpty || mods == .command, !e.isARepeat, let w = e.window, w.attachedSheet == nil, !w.isSheet,
                let c = e.charactersIgnoringModifiers?.first
            else { return false }
            return key(c, command: mods == .command, inText: w.firstResponder is NSText)
        }
    #endif
}

extension View {
    func answerKeys(_ ask: OpenAsk, on: Bool, press: @escaping (AskKey) -> Void) -> some View {
        modifier(AnswerKeysHere(ask: ask, on: on, press: press))
    }
}

private struct AnswerKeysHere: ViewModifier {
    let ask: OpenAsk
    let on: Bool
    let press: (AskKey) -> Void
    @State private var panel = UUID()

    func body(content: Content) -> some View {
        let keys = AnswerKeys.shared
        content
            .onAppear(perform: update)
            .onDisappear { keys.hide(panel) }
            .onChange(of: ask) { _, _ in update() }
            .onChange(of: on) { _, _ in update() }
            .onChange(of: keys.pressed) { _, pressed in
                guard let pressed, pressed.ask == ask.id, on else { return }
                press(pressed.key)
            }
            #if os(iOS)
                .background { if on, keys.keyboard, keys.target?.id == ask.id { DigitKeys(options: ask.options) } }
            #endif
    }

    private func update() {
        if on { AnswerKeys.shared.show(panel, ask) } else { AnswerKeys.shared.hide(panel) }
    }
}

#if os(iOS)
    private struct DigitKeys: View {
        let options: Int

        var body: some View {
            ForEach(0..<min(9, options), id: \.self) { i in
                Button("") {
                    let typing = Responder.current() as? UIKeyInput
                    if !AnswerKeys.shared.key(Character("\(i + 1)"), inText: typing != nil) { typing?.insertText("\(i + 1)") }
                }
                .keyboardShortcut(KeyEquivalent(Character("\(i + 1)")), modifiers: [])
                .opacity(0)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
            }
        }
    }

    private enum Responder {
        @MainActor
        static func current() -> UIResponder? {
            UIResponder.firstFound = nil
            UIApplication.shared.sendAction(#selector(UIResponder.reportFirst), to: nil, from: nil, for: nil)
            return UIResponder.firstFound
        }
    }

    extension UIResponder {
        fileprivate static weak var firstFound: UIResponder?

        @objc fileprivate func reportFirst() { Self.firstFound = self }
    }
#endif
