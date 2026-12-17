#if os(iOS)
    import ObjectiveC
    import SwiftUI
    import UIKit

    @MainActor
    enum DiagEscape {
        static var found: UIResponder?

        static var last: [String: String] = [:]

        static var installed = false

        static func log(_ s: String) {
            NSLog("ZEUSDIAG %@", s)
        }

        static func once(_ key: String, _ s: String) {
            guard last[key] != s else { return }
            last[key] = s
            log("\(key) \(s)")
        }

        static var firstResponder: String {
            found = nil
            UIApplication.shared.sendAction(#selector(UIResponder.zeusDiagFind(_:)), to: nil, from: nil, for: nil)
            guard let r = found else { return "none" }
            var chain: [String] = []
            var next: UIResponder? = r
            while let n = next, chain.count < 14 {
                chain.append(String(String(describing: type(of: n)).prefix(48)))
                next = n.next
            }
            return chain.joined(separator: " > ")
        }

        static var keyWindow: UIWindow? {
            UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.flatMap(\.windows).first { $0.isKeyWindow }
        }

        static var focused: String {
            guard let w = keyWindow, let f = UIFocusSystem.focusSystem(for: w)?.focusedItem else { return "none" }
            return String(String(describing: type(of: f)).prefix(60))
        }

        static func install() {
            guard !installed else { return }
            installed = true
            guard let a = class_getInstanceMethod(UIApplication.self, #selector(UIApplication.sendEvent(_:))),
                let b = class_getInstanceMethod(UIApplication.self, #selector(UIApplication.zeusDiagSendEvent(_:)))
            else { return }
            method_exchangeImplementations(a, b)
            log("installed")
        }
    }

    extension UIResponder {
        @objc func zeusDiagFind(_ sender: Any?) {
            DiagEscape.found = self
        }
    }

    extension UIApplication {
        @objc func zeusDiagSendEvent(_ event: UIEvent) {
            if event.type == .touches, let t = event.allTouches?.first, t.phase == .began {
                DiagEscape.log("touch first=\(DiagEscape.firstResponder)")
            }
            if let p = event as? UIPressesEvent {
                let keys = p.allPresses.map { press -> String in
                    let c = press.key?.charactersIgnoringModifiers ?? "?"
                    return "\(c == UIKeyCommand.inputEscape ? "ESC" : c):\(press.phase.rawValue)"
                }
                let window = DiagEscape.keyWindow.map { String(describing: type(of: $0)) } ?? "none"
                DiagEscape.log("press \(keys) first=\(DiagEscape.firstResponder) focused=\(DiagEscape.focused) keyWindow=\(window)")
            }
            zeusDiagSendEvent(event)
        }
    }

    struct DiagResponder: ViewModifier {
        @Environment(Nav.self) private var nav

        func body(content: Content) -> some View {
            content.task {
                DiagEscape.install()
                while !Task.isCancelled {
                    DiagEscape.once("first responder", DiagEscape.firstResponder)
                    DiagEscape.once("focused", DiagEscape.focused)
                    DiagEscape.once("step", "\(nav.escapes(paneShown: nav.pane))")
                    try? await Task.sleep(for: .milliseconds(300))
                }
            }
        }
    }
#endif
