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

        static var focusOn: Bool {
            ProcessInfo.processInfo.environment["E2E_DIAG_FOCUS"] == "1"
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

    struct DiagFillKeys: ViewModifier {
        @Environment(Nav.self) private var nav
        @FocusState private var keys: Bool

        func body(content: Content) -> some View {
            content
                .focusable(DiagEscape.focusOn, interactions: .edit)
                .focusEffectDisabled()
                .focused($keys)
                .onKeyPress(.escape) {
                    DiagEscape.log("overlay keypress step=\(nav.escapes(paneShown: true))")
                    return .ignored
                }
                .onAppear {
                    DiagEscape.log("overlay appears focusOn=\(DiagEscape.focusOn)")
                    if DiagEscape.focusOn { keys = true }
                }
                .onChange(of: keys) { _, k in DiagEscape.log("overlay focused=\(k)") }
        }
    }
#endif
