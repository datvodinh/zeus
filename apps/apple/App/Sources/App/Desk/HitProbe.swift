#if os(iOS)
    import ObjectiveC
    import SwiftUI
    import UIKit

    @MainActor
    final class HitLog {
        static let shared = HitLog()
        static let kind = UserDefaults.standard.integer(forKey: "paneKind")
        private var lines: [String] = []
        private var count = 0
        var words: String { lines.joined(separator: "\n") }

        func say(_ s: String) {
            count += 1
            lines.append("\(count) \(s)")
            if lines.count > 80 { lines.removeFirst(lines.count - 80) }
        }

        static func start() {
            guard let a = class_getInstanceMethod(UIWindow.self, #selector(UIWindow.sendEvent(_:))),
                let b = class_getInstanceMethod(UIWindow.self, #selector(UIWindow.probeSendEvent(_:)))
            else { return }
            method_exchangeImplementations(a, b)
        }
    }

    extension UIWindow {
        @objc fileprivate func probeSendEvent(_ event: UIEvent) {
            let touches = event.type == .touches ? Array(event.allTouches ?? []) : []
            for t in touches where t.phase == .began { HitLog.shared.say("down \(about(t))") }
            probeSendEvent(event)
            for t in touches where t.phase == .ended || t.phase == .cancelled {
                HitLog.shared.say("\(t.phase == .ended ? "up" : "cancelled") \(about(t))")
            }
        }

        private func about(_ t: UITouch) -> String {
            let p = t.location(in: self)
            var names: [String] = []
            var view = t.view
            while let now = view, names.count < 5 {
                names.append(String(String(describing: type(of: now)).prefix(44)))
                view = now.superview
            }
            let gestures = (t.gestureRecognizers ?? []).map { g in
                "\(String(describing: type(of: g)).prefix(36)):\(g.state.rawValue)\(g.isEnabled ? "" : "off")"
            }
            return "\(Int(p.x)),\(Int(p.y)) on \(names.joined(separator: " < ")) with \(gestures.joined(separator: " "))"
        }
    }

    struct HitProbe: UIViewRepresentable {
        func makeUIView(context: Context) -> HitWords { HitWords(frame: .zero) }
        func updateUIView(_ view: HitWords, context: Context) {}
    }

    final class HitWords: UIView {
        override init(frame: CGRect) {
            super.init(frame: frame)
            isAccessibilityElement = true
            accessibilityIdentifier = "probe-log"
            isUserInteractionEnabled = false
        }

        required init?(coder: NSCoder) { nil }

        override var accessibilityLabel: String? {
            get { HitLog.shared.words }
            set { _ = newValue }
        }
    }
#endif
