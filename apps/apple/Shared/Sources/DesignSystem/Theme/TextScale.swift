import AppRules
import SwiftUI

@Observable
public final class TextScale: @unchecked Sendable {
    public static let shared = TextScale()
    public static let defaultStep = Sizes.defaultStep
    private static let sizes: [DynamicTypeSize] = [.small, .large, .xLarge, .xxLarge, .xxxLarge]
    private static let padSizes: [DynamicTypeSize] = [.xSmall, .medium, .large, .xLarge, .xxLarge]

    public var scale: Sizes {
        didSet {
            guard scale != oldValue else { return }
            step = Self.saved(scale)
        }
    }

    public var step: Int {
        didSet { UserDefaults.standard.set(step, forKey: scale.stepKey) }
    }

    private init() {
        let first: Sizes = Kit.pointer ? .mac : .phone
        scale = first
        step = Self.saved(first)
    }

    private static func saved(_ scale: Sizes) -> Int {
        Sizes.clamp(UserDefaults.standard.object(forKey: scale.stepKey) as? Int ?? defaultStep)
    }

    public var factor: CGFloat { CGFloat(Sizes.factor(step: step)) }

    public var system: DynamicTypeSize { (scale == .pad ? Self.padSizes : Self.sizes)[step] }

    public var roomy: Bool { step >= 3 }

    public func font(_ size: CGFloat) -> CGFloat { CGFloat(Sizes.points(Double(size), step: step)) }
}

extension CGFloat {
    public var grown: CGFloat { (self * TextScale.shared.factor).rounded() }
}

public struct TextSized: ViewModifier {
    public init() {}

    public func body(content: Content) -> some View {
        content.dynamicTypeSize(TextScale.shared.system)
    }
}
