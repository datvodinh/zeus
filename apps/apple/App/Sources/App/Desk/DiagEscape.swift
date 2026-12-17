#if os(iOS)
    import SwiftUI
    import UIKit

    @MainActor
    enum DiagEscape {
        static var found: UIResponder?

        static var last: [String: String] = [:]

        static func log(_ s: String) {
            print("ZEUSDIAG \(s)")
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
    }

    extension UIResponder {
        @objc func zeusDiagFind(_ sender: Any?) {
            DiagEscape.found = self
        }
    }

    struct DiagResponder: ViewModifier {
        @Environment(Nav.self) private var nav

        func body(content: Content) -> some View {
            content.task {
                while !Task.isCancelled {
                    DiagEscape.once("first responder", DiagEscape.firstResponder)
                    DiagEscape.once("step", "\(nav.escapes(paneShown: nav.pane))")
                    try? await Task.sleep(for: .milliseconds(300))
                }
            }
        }
    }
#endif
