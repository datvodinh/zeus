#if os(macOS)
    import AppKit
    import SwiftUI

    struct MacColumnPin: NSViewRepresentable {
        let width: CGFloat
        let range: ClosedRange<CGFloat>
        let on: Bool
        let dragged: (CGFloat) -> Void

        func makeNSView(context: Context) -> Probe { Probe(self) }

        func updateNSView(_ view: Probe, context: Context) {
            let was = view.wanted
            view.wanted = self
            if on, !was.on { view.later(after: 0.4) } else if was.range != range { view.later() }
        }

        final class Probe: NSView {
            var wanted: MacColumnPin
            private weak var watched: NSSplitView?
            private var token: NSObjectProtocol?
            private var placed = false
            private var drags = false
            private var second = 0.0
            private var spent = 0

            @MainActor
            private struct Column {
                let split: NSSplitView
                let item: NSSplitViewItem
                let index: Int

                var width: CGFloat { item.viewController.view.frame.width }
            }

            init(_ wanted: MacColumnPin) {
                self.wanted = wanted
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            private func steps(to width: CGFloat?) -> CGFloat {
                guard let column else { return 0 }
                if let width {
                    drags = true
                    Edges.shared.steps()
                    column.split.setPosition(width, ofDividerAt: column.index)
                    later(after: 0.3)
                }
                return column.width
            }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                if window != nil { FeedProbe.side = { [weak self] in self?.steps(to: $0) ?? 0 } }
                if window == nil { leave() } else { later() }
            }

            func later(after delay: TimeInterval = 0) {
                NSObject.cancelPreviousPerformRequests(withTarget: self, selector: #selector(pin), object: nil)
                perform(#selector(pin), with: nil, afterDelay: delay)
            }

            private func leave() {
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
                return Column(split: split, item: items[index], index: index)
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

            /// Its width is written down when you let go of the edge. At each step that would have the columns laid out again.
            private func resized(_ byHand: Bool) {
                if byHand {
                    drags = true
                    Edges.shared.steps()
                }
                later(after: drags ? 0.3 : 0)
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
                let fits = wide >= range.lowerBound - 0.5 && wide <= range.upperBound + 0.5
                if drags {
                    drags = false
                    if placed, fits {
                        wanted.dragged(wide)
                        return
                    }
                }
                guard !placed || !fits else { return }
                spent += 1
                placed = true
                if abs(wide - wanted.width) >= 1 { column.split.setPosition(wanted.width, ofDividerAt: column.index) }
            }
        }
    }
#endif
