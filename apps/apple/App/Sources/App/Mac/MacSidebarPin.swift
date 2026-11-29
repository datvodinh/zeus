#if os(macOS)
import AppKit
import os
import SwiftUI

/// Holds the sidebar at its width (mac-spec, The window). On macOS 27 a split view that also has an inspector can
/// lay its sidebar out at its smallest width, whatever `navigationSplitViewColumnWidth` says, so this sets the width
/// on the split view's own item and puts the divider back when it strays. `on` is false while the sidebar is hidden.
struct MacSidebarPin: NSViewRepresentable {
    let width: CGFloat
    let on: Bool

    func makeNSView(context: Context) -> NSView { Probe(width: width, on: on) }

    func updateNSView(_ view: NSView, context: Context) {
        guard let probe = view as? Probe, probe.on != on else { return }
        probe.on = on
        probe.later()
    }

    private final class Probe: NSView {
        private let width: CGFloat
        var on: Bool
        private weak var watched: NSSplitView?
        private var token: NSObjectProtocol?
        /// Corrections in the current second: past a few, the system has it its way and this stops fighting.
        private var second = 0.0
        private var spent = 0

        init(width: CGFloat, on: Bool) {
            self.width = width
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
                  let index = controller.splitViewItems.firstIndex(where: { isDescendant(of: $0.viewController.view) }) else { return }
            if watched !== split { watch(split) }
            let item = controller.splitViewItems[index]
            let now = Date.timeIntervalSinceReferenceDate
            if now - second > 1 { second = now; spent = 0 }
            MacTrial.note("sidebar item \(index) of \(controller.splitViewItems.count): \(item.viewController.view.frame.width) wide, "
                + "min \(item.minimumThickness) max \(item.maximumThickness), collapsed \(item.isCollapsed), on \(on), spent \(spent)")
            guard on, !item.isCollapsed, spent < 6 else { return }
            if item.minimumThickness != width || item.maximumThickness != width {
                spent += 1
                item.minimumThickness = width
                item.maximumThickness = width
            }
            if index == 0, abs(item.viewController.view.frame.width - width) > 0.5 {
                spent += 1
                split.setPosition(width, ofDividerAt: 0)
            }
        }
    }
}

/// Layout trials for the picture run, debug builds only (`E2E_MAC_LAYOUT`): "plain" leaves the sidebar's width to
/// SwiftUI, "bare" also drops the inspector. Under a test broker, what the window measures goes to the system log
/// (subsystem `mac-layout`).
@MainActor
enum MacTrial {
    #if DEBUG
    static let name = ProcessInfo.processInfo.environment["E2E_MAC_LAYOUT"] ?? ""
    private static let log = ProcessInfo.processInfo.environment["E2E_BROKER_URL"] == nil ? nil : Logger(subsystem: "mac-layout", category: "trial")
    #else
    static let name = ""
    #endif

    static func note(_ line: @autoclosure () -> String) {
        #if DEBUG
        guard let log else { return }
        let text = line()
        log.notice("\(text, privacy: .public)")
        #endif
    }
}
#endif
