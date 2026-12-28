import AppRules
import DesignSystem
import SwiftUI

/// `Softened` blurs what lies behind it, fully at its top edge and not at all at its foot, in one pass of the compositor. The
/// app does nothing while a page scrolls there. A material of SwiftUI would tint it, and the system's edge effect darkens it.
/// The filter has no public name: where it is missing, nothing is blurred.
@MainActor
private enum VariableBlur {
    private static let edge = Kit.pick(SoftEdge.pad, pad: .pad, mac: .mac)
    private static let slope: CGImage? = {
        let high = 256
        let space = CGColorSpaceCreateDeviceRGB()
        let info = CGImageAlphaInfo.premultipliedLast.rawValue
        guard let page = CGContext(data: nil, width: 1, height: high, bitsPerComponent: 8, bytesPerRow: 0, space: space, bitmapInfo: info) else { return nil }
        for y in 0..<high {
            page.setFillColor(CGColor(srgbRed: 0, green: 0, blue: 0, alpha: edge.part((Double(y) + 0.5) / Double(high))))
            page.fill(CGRect(x: 0, y: high - 1 - y, width: 1, height: 1))
        }
        return page.makeImage()
    }()

    static func filter(of kind: AnyClass) -> NSObject? {
        let named = NSSelectorFromString("filterWithType:")
        guard let slope, (kind as AnyObject).responds(to: named) else { return nil }
        let filter = (kind as AnyObject).perform(named, with: "variableBlur")?.takeUnretainedValue() as? NSObject
        filter?.setValue(edge.spread / 2, forKey: "inputRadius")
        filter?.setValue(slope, forKey: "inputMaskImage")
        filter?.setValue(true, forKey: "inputNormalizeEdges")
        return filter
    }
}

#if os(macOS)
    struct Softened: NSViewRepresentable {
        func makeNSView(context: Context) -> NSView { Pane() }
        func updateNSView(_ view: NSView, context: Context) {}

        private final class Pane: NSView {
            private let back = (NSClassFromString("CABackdropLayer") as? CALayer.Type)?.init()

            override init(frame: NSRect) {
                super.init(frame: frame)
                wantsLayer = true
                guard let back, let kind = NSClassFromString("CAFilter"), let filter = VariableBlur.filter(of: kind) else { return }
                back.filters = [filter]
                layer?.addSublayer(back)
            }

            required init?(coder: NSCoder) { nil }

            override func setFrameSize(_ size: NSSize) {
                super.setFrameSize(size)
                CATransaction.begin()
                CATransaction.setDisableActions(true)
                back?.frame = CGRect(origin: .zero, size: size)
                CATransaction.commit()
            }

            override func hitTest(_ point: NSPoint) -> NSView? { nil }
        }
    }
#else
    struct Softened: UIViewRepresentable {
        func makeUIView(context: Context) -> UIView { Pane() }
        func updateUIView(_ view: UIView, context: Context) {}

        /// The system's blur with its own filter, without its tint, and with every pixel of the page behind it: the system takes
        /// one in four each way, and where the blur is weak that shows as blocks. It puts all of it back when its look changes.
        private final class Pane: UIVisualEffectView {
            private var soft = false

            init() {
                super.init(effect: UIBlurEffect(style: .regular))
                isUserInteractionEnabled = false
                registerForTraitChanges([UITraitUserInterfaceStyle.self, UITraitAccessibilityContrast.self, UITraitActiveAppearance.self]) { (pane: Self, _: UITraitCollection) in
                    pane.soft = false
                    DispatchQueue.main.async { pane.soften() }
                }
            }

            required init?(coder: NSCoder) { nil }

            override func layoutSubviews() {
                super.layoutSubviews()
                if soft, let back = subviews.first?.layer {
                    NSLog("BLUR laid out %@: scale %@, filters %d", NSStringFromCGRect(frame), String(describing: back.value(forKey: "scale")), back.filters?.count ?? 0)
                }
                soften()
            }

            override func didMoveToWindow() {
                super.didMoveToWindow()
                soft = false
                soften()
            }

            private func soften() {
                guard !soft, let back = subviews.first?.layer, let own = back.filters?.first as? NSObject else { return }
                soft = true
                guard let filter = VariableBlur.filter(of: type(of: own)) else {
                    isHidden = true
                    return
                }
                back.filters = [filter]
                let asked = Double(UserDefaults.standard.string(forKey: "blurScale") ?? "") ?? 1
                NSLog("BLUR softened %@: the system had %@, asked %f", NSStringFromCGRect(frame), String(describing: back.value(forKey: "scale")), asked)
                if asked > 0 { back.setValue(asked, forKey: "scale") }
                for tint in subviews.dropFirst() { tint.isHidden = true }
            }
        }
    }
#endif
