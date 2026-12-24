#if os(macOS)
    import AppKit
    import DesignSystem
    import QuartzCore
    import SwiftUI

    struct MacColumnPin: NSViewRepresentable {
        let width: CGFloat
        let range: ClosedRange<CGFloat>
        let on: Bool
        let key: String
        let dragged: (CGFloat) -> Void

        func makeNSView(context: Context) -> Probe { Probe(self) }

        func updateNSView(_ view: Probe, context: Context) {
            let was = view.wanted
            view.wanted = self
            if on, !was.on { view.later(after: 0.4) } else if was.key != key || was.range != range { view.later() }
        }

        final class Probe: NSView {
            var wanted: MacColumnPin
            private weak var watched: NSSplitView?
            private var token: NSObjectProtocol?
            private var placed: String?
            private var drags = false
            private var second = 0.0
            private var spent = 0
            private var slide: Slide?

            private struct Slide {
                let link: CADisplayLink
                let start: Double
                let from: CGFloat
                let to: CGFloat
            }

            @MainActor
            private struct Column {
                let split: NSSplitView
                let item: NSSplitViewItem
                let index: Int
                let last: Int

                var width: CGFloat { item.viewController.view.frame.width }
                var trails: Bool { index > 0 && index == last }

                func put(_ width: CGFloat) {
                    if trails {
                        split.setPosition(split.bounds.width - width - split.dividerThickness, ofDividerAt: index - 1)
                    } else {
                        split.setPosition(width, ofDividerAt: index)
                    }
                }
            }

            init(_ wanted: MacColumnPin) {
                self.wanted = wanted
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                if window == nil { leave() } else { later() }
            }

            func later(after delay: TimeInterval = 0) {
                NSObject.cancelPreviousPerformRequests(withTarget: self, selector: #selector(pin), object: nil)
                perform(#selector(pin), with: nil, afterDelay: delay)
            }

            private func leave() {
                stop()
                if let token { NotificationCenter.default.removeObserver(token) }
                token = nil
                watched = nil
            }

            private var column: Column? {
                var view = superview
                while let v = view, !(v is NSSplitView) { view = v.superview }
                guard let split = view as? NSSplitView, let controller = split.delegate as? NSSplitViewController else { return nil }
                let items = controller.splitViewItems
                guard let index = items.firstIndex(where: { isDescendant(of: $0.viewController.view) }) else { return nil }
                return Column(split: split, item: items[index], index: index, last: items.count - 1)
            }

            private func watch(_ split: NSSplitView) {
                guard watched !== split else { return }
                if let token { NotificationCenter.default.removeObserver(token) }
                watched = split
                let center = NotificationCenter.default
                token = center.addObserver(forName: NSSplitView.didResizeSubviewsNotification, object: split, queue: .main) { [weak self] note in
                    let byHand = note.userInfo?["NSSplitViewUserResizeKey"] != nil
                    MainActor.assumeIsolated { self?.resized(byHand) }
                }
            }

            private func resized(_ byHand: Bool) {
                if byHand { drags = true }
                if slide == nil { later() }
            }

            @objc private func pin() {
                guard window != nil, let column else { return }
                watch(column.split)
                let now = Date.timeIntervalSinceReferenceDate
                if now - second > 1 {
                    second = now
                    spent = 0
                }
                guard wanted.on, !column.item.isCollapsed, spent < 6 else { return }
                let range = wanted.range
                if column.item.minimumThickness != range.lowerBound || column.item.maximumThickness != range.upperBound {
                    spent += 1
                    column.item.minimumThickness = range.lowerBound
                    column.item.maximumThickness = range.upperBound
                }
                let wide = column.width
                if drags {
                    drags = false
                    if placed == wanted.key, range.contains(wide) {
                        wanted.dragged(wide)
                        return
                    }
                }
                guard placed != wanted.key || wide < range.lowerBound - 0.5 || wide > range.upperBound + 0.5 else { return }
                spent += 1
                let first = placed == nil
                placed = wanted.key
                guard abs(wide - wanted.width) >= 1 else { return }
                if first { column.put(wanted.width) } else { start(from: wide, to: wanted.width) }
            }

            private func start(from: CGFloat, to: CGFloat) {
                stop()
                let link = displayLink(target: self, selector: #selector(step(_:)))
                slide = Slide(link: link, start: CACurrentMediaTime(), from: from, to: to)
                link.add(to: .main, forMode: .common)
            }

            private func stop() {
                slide?.link.invalidate()
                slide = nil
            }

            @objc private func step(_ link: CADisplayLink) {
                guard let slide, let column else {
                    stop()
                    return
                }
                let time = link.targetTimestamp - slide.start
                let spring = Spring(duration: 0.33, bounce: 0)
                let by = spring.value(target: slide.to - slide.from, initialVelocity: 0, time: max(0, time))
                let over = time > spring.settlingDuration || abs(slide.to - slide.from - by) < 0.5
                column.put(over ? slide.to : (slide.from + by).rounded())
                if over { stop() }
            }
        }
    }
#endif
