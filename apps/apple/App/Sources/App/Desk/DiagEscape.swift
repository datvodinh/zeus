#if os(iOS)
    import SwiftUI
    import UIKit

    @MainActor
    enum DiagEscape {
        static var found: UIResponder?

        static var last = ""

        static func log(_ s: String) {
            print("ZEUSDIAG \(s)")
        }

        static func once(_ s: String) {
            guard s != last else { return }
            last = s
            log(s)
        }

        static var firstResponder: String {
            found = nil
            UIApplication.shared.sendAction(#selector(UIResponder.zeusDiagFind(_:)), to: nil, from: nil, for: nil)
            guard let r = found else { return "none" }
            var chain: [String] = []
            var next: UIResponder? = r
            while let n = next, chain.count < 14 {
                chain.append(String(describing: type(of: n)))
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
                    nav.escape(paneShown: true)
                    return .handled
                }
                .onAppear {
                    DiagEscape.log("overlay appears focusOn=\(DiagEscape.focusOn)")
                    if DiagEscape.focusOn { keys = true }
                }
                .onChange(of: keys) { _, k in DiagEscape.log("overlay focused=\(k)") }
                .background {
                    Button("Escape Key") {
                        DiagEscape.log("overlay button step=\(nav.escapes(paneShown: true))")
                        nav.escape(paneShown: true)
                    }
                    .keyboardShortcut(.escape, modifiers: [])
                    .frame(width: 0, height: 0)
                    .opacity(0)
                    .accessibilityHidden(true)
                }
                .task {
                    for i in 0..<16 {
                        DiagEscape.log("t\(i) first responder: \(DiagEscape.firstResponder)")
                        try? await Task.sleep(for: .milliseconds(500))
                    }
                }
        }
    }
#endif
