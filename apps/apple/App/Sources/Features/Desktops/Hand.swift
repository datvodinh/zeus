#if os(iOS)
    import AppRules
    import SwiftUI
    import UIKit

    struct Hand: UIViewRepresentable {
        let size: CGSize
        let at: CGPoint
        let direct: Bool
        let move: (CGPoint) -> Void
        let send: (ScreenInputEvent) -> Void

        func makeUIView(context: Context) -> HandView { HandView(self) }

        func updateUIView(_ view: HandView, context: Context) { view.hand = self }
    }

    final class HandView: UIView {
        private struct Grip {
            let start: CGPoint
            var last: CGPoint
            var at: CGPoint
            var still = true
            var done = false
        }

        private static let slip = 6.0
        private static let notch = 14.0

        var hand: Hand
        private var fingers: Set<UITouch> = []
        private var grip: Grip?
        private var wheel: (y: CGFloat, left: CGFloat)?
        private var hold: Task<Void, Never>?

        init(_ hand: Hand) {
            self.hand = hand
            super.init(frame: .zero)
            isMultipleTouchEnabled = true
        }

        @available(*, unavailable)
        required init?(coder: NSCoder) { nil }

        override func touchesBegan(_ touches: Set<UITouch>, with event: UIEvent?) {
            fingers.formUnion(touches)
            hold?.cancel()
            guard fingers.count == 1, let p = middle else {
                grip = nil
                wheel = (middle?.y ?? 0, 0)
                return
            }
            grip = Grip(start: p, last: p, at: hand.direct ? pixel(p) : hand.at)
            hold = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(500))
                if !Task.isCancelled { self?.held() }
            }
        }

        override func touchesMoved(_ touches: Set<UITouch>, with event: UIEvent?) {
            guard let p = middle else { return }
            if let wheel {
                roll(from: wheel, to: p)
                return
            }
            guard var g = grip, !g.done else { return }
            if hypot(p.x - g.start.x, p.y - g.start.y) >= Self.slip { g.still = false }
            if !hand.direct {
                let to = Trackpad.moved(
                    (g.at.x, g.at.y), by: (p.x - g.last.x, p.y - g.last.y), pad: bounds.width, screen: (hand.size.width, hand.size.height))
                g.at = CGPoint(x: to.x, y: to.y)
                if !g.still { hand.move(g.at) }
            }
            g.last = p
            grip = g
        }

        override func touchesEnded(_ touches: Set<UITouch>, with event: UIEvent?) { lift(touches, counts: true) }

        override func touchesCancelled(_ touches: Set<UITouch>, with event: UIEvent?) { lift(touches, counts: false) }

        private var middle: CGPoint? {
            guard !fingers.isEmpty else { return nil }
            let all = fingers.map { $0.location(in: self) }
            let count = CGFloat(all.count)
            return CGPoint(x: all.map(\.x).reduce(0, +) / count, y: all.map(\.y).reduce(0, +) / count)
        }

        private func held() {
            guard var g = grip, g.still else { return }
            g.done = true
            grip = g
            UIImpactFeedbackGenerator(style: .medium).impactOccurred()
            act("click", g.at, button: "right")
        }

        private func roll(from was: (y: CGFloat, left: CGFloat), to p: CGPoint) {
            let left = was.left + was.y - p.y
            let turns = (left / Self.notch).rounded(.towardZero)
            wheel = (p.y, left - turns * Self.notch)
            guard turns != 0 else { return }
            let at = hand.direct ? pixel(p) : hand.at
            hand.send(ScreenInputEvent(action: "scroll", x: Int(at.x), y: Int(at.y), dy: Int(turns)))
        }

        private func lift(_ touches: Set<UITouch>, counts: Bool) {
            let end = middle
            fingers.subtract(touches)
            hold?.cancel()
            let g = grip
            grip = nil
            if fingers.isEmpty { wheel = nil }
            guard let g, !g.done, counts else { return }
            if g.still {
                act("click", g.at)
                return
            }
            guard hand.direct, let end else {
                act("move", g.at)
                return
            }
            let to = pixel(end)
            hand.send(ScreenInputEvent(action: "drag", x: Int(g.at.x), y: Int(g.at.y), toX: Int(to.x), toY: Int(to.y)))
        }

        private func act(_ action: String, _ p: CGPoint, button: String = "") {
            hand.send(ScreenInputEvent(action: action, x: Int(p.x.rounded()), y: Int(p.y.rounded()), button: button))
        }

        private func pixel(_ p: CGPoint) -> CGPoint { hand.size.pixel(at: p, in: bounds.size) }
    }
#endif
