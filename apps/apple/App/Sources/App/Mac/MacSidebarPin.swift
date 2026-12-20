#if os(macOS)
    import AppKit
    import DesignSystem
    import SwiftUI

    /// Keeps the sidebar inside its range. On macOS 27 `navigationSplitViewColumnWidth` does not reach the split view's
    /// own item, and a first launch opens with the divider at 144. So this sets the range on the item and puts the
    /// divider at `width` on the first launch or when it is out of range. `on` is false while the sidebar is hidden.
    struct MacSidebarPin: NSViewRepresentable {
        static let placed = "sidebarPlaced"
        let width: CGFloat
        let range: ClosedRange<CGFloat>
        let on: Bool

        func makeNSView(context: Context) -> NSView { Probe(width: width, range: range, on: on) }

        func updateNSView(_ view: NSView, context: Context) {
            guard let probe = view as? Probe, probe.on != on else { return }
            probe.on = on
            probe.later()
        }

        private final class Probe: NSView {
            private let width: CGFloat
            private let range: ClosedRange<CGFloat>
            var on: Bool
            private weak var watched: NSSplitView?
            private var token: NSObjectProtocol?
            /// Corrections in the current second: past a few, the system has it its way and this stops fighting.
            private var second = 0.0
            private var spent = 0

            init(width: CGFloat, range: ClosedRange<CGFloat>, on: Bool) {
                self.width = width
                self.range = range
                self.on = on
                super.init(frame: .zero)
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                later()
            }

            func later() {
                NSObject.cancelPreviousPerformRequests(withTarget: self, selector: #selector(pin), object: nil)
                perform(#selector(pin), with: nil, afterDelay: 0)
            }

            private var split: NSSplitView? {
                var view = superview
                while let v = view {
                    if let s = v as? NSSplitView { return s }
                    view = v.superview
                }
                return nil
            }

            private func watch(_ split: NSSplitView) {
                if let token { NotificationCenter.default.removeObserver(token) }
                watched = split
                token = NotificationCenter.default.addObserver(forName: NSSplitView.didResizeSubviewsNotification, object: split, queue: .main) { [weak self] _ in
                    MainActor.assumeIsolated { self?.later() }
                }
            }

            @objc private func pin() {
                guard window != nil, let split, let controller = split.delegate as? NSSplitViewController,
                    let index = controller.splitViewItems.firstIndex(where: { isDescendant(of: $0.viewController.view) })
                else { return }
                if watched !== split { watch(split) }
                let item = controller.splitViewItems[index]
                let now = Date.timeIntervalSinceReferenceDate
                if now - second > 1 {
                    second = now
                    spent = 0
                }
                guard on, !item.isCollapsed, spent < 6 else { return }
                if item.minimumThickness != range.lowerBound || item.maximumThickness != range.upperBound {
                    spent += 1
                    item.minimumThickness = range.lowerBound
                    item.maximumThickness = range.upperBound
                }
                let wide = item.viewController.view.frame.width
                let fresh = !UserDefaults.standard.bool(forKey: MacSidebarPin.placed)
                if index == 0, fresh || wide < range.lowerBound - 0.5 || wide > range.upperBound + 0.5 {
                    spent += 1
                    UserDefaults.standard.set(true, forKey: MacSidebarPin.placed)
                    split.setPosition(width, ofDividerAt: 0)
                }
            }
        }
    }
#endif
