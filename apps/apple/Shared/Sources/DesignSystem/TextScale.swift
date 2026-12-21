import AppRules
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// The app's own text size, set in Account > Text size and independent of the system setting: five steps, `.xLarge`
/// by default. Sizes are written at `.large` for text under 24 pt and at `.xLarge` for display text and metrics. An
/// iPad's desk is at 0.9 of that and the Mac's window at the desk set: `Sizes` in `AppRules`, apps.md, Sizes.
@Observable
public final class TextScale: @unchecked Sendable {
    public static let shared = TextScale()
    public static let sizes: [DynamicTypeSize] = [.large, .xLarge, .xxLarge, .xxxLarge, .accessibility1]
    /// What the system's own text (menus, alerts, pickers) is set in on an iPad's desk: a step under `sizes`, which is
    /// those sizes at about 0.9.
    public static let deskSizes: [DynamicTypeSize] = [.medium, .large, .xLarge, .xxLarge, .xxxLarge]
    public static let defaultStep = Sizes.defaultStep
    #if os(macOS)
        private static let mac = true
    #else
        private static let mac = false
    #endif

    /// 0.8 in the Mac's window, 0.9 on an iPad's desk, 1 on the iPhone.
    public static var platform: CGFloat { CGFloat(shared.scale.factor) }

    /// Which sizes the app draws. Each has its own saved step on an iPad, so a change of scale picks its step up.
    public var scale: Sizes {
        didSet {
            guard scale != oldValue else { return }
            step = Self.saved(scale)
        }
    }

    public var step: Int {
        didSet { UserDefaults.standard.set(step, forKey: scale.stepKey(mac: Self.mac)) }
    }

    private init() {
        let first: Sizes = Self.mac ? .mac : .phone
        scale = first
        step = Self.saved(first)
    }

    private static func saved(_ scale: Sizes) -> Int {
        Sizes.clamp(UserDefaults.standard.object(forKey: scale.stepKey(mac: mac)) as? Int ?? defaultStep)
    }

    public var size: DynamicTypeSize { Self.sizes[step] }

    /// The Dynamic Type size the system's own text follows.
    public var system: DynamicTypeSize { scale == .desk && !Self.mac ? Self.deskSizes[step] : size }

    /// From `.xxxLarge` up, two-column grids become one column and paired buttons stack.
    public var roomy: Bool { step >= 3 }

    /// How much text under 24 pt grows from its `.large` size.
    public var text: CGFloat { Self.platform * points(display: false, size) / points(display: false, written) }

    /// How much display text and layout metrics grow from their default-step size.
    public var display: CGFloat { Self.platform * points(display: true, size) / points(display: true, .xLarge) }

    /// How much a row height, cover height or column width grows from its default-step size.
    public var layout: CGFloat { Self.platform * points(display: false, size) / points(display: false, .xLarge) }

    /// How much a size written in Mac points (mac-spec) grows from the default step.
    public var grow: CGFloat { layout / Self.platform }

    public func font(_ size: CGFloat) -> CGFloat {
        if scale.wide { return CGFloat(scale.font(Double(size), step: step)) }
        return (size * (size >= 24 ? display : text)).rounded()
    }

    private func points(display: Bool, _ size: DynamicTypeSize) -> CGFloat {
        let at = Self.sizes.firstIndex(of: size) ?? Self.defaultStep
        #if os(iOS)
            if scale == .phone {
                let traits = UITraitCollection(preferredContentSizeCategory: Self.category(size))
                return UIFontMetrics(forTextStyle: display ? .title1 : .body).scaledValue(for: 100, compatibleWith: traits)
            }
        #endif
        return CGFloat((display ? Sizes.title : Sizes.body)[at])
    }

    /// The step the app's text sizes are written at: `.large` on the iPhone; on the desk the default step, so a
    /// written size draws at the desk's factor there.
    private var written: DynamicTypeSize { scale.wide ? .xLarge : .large }

    #if os(iOS)
        private static func category(_ s: DynamicTypeSize) -> UIContentSizeCategory {
            switch s {
            case .large: .large
            case .xLarge: .extraLarge
            case .xxLarge: .extraExtraLarge
            case .xxxLarge: .extraExtraExtraLarge
            case .accessibility1: .accessibilityMedium
            default: .large
            }
        }
    #endif
}

extension Font {
    /// A design size that follows the text size.
    public static func scaled(size: CGFloat, weight: Font.Weight = .regular, design: Font.Design = .default) -> Font {
        .system(size: TextScale.shared.font(size), weight: weight, design: design)
    }
}

extension Font {
    /// A size written in Mac points (mac-spec), following the text size.
    public static func mac(size: CGFloat, weight: Font.Weight = .regular) -> Font {
        .system(size: (size * TextScale.shared.grow).rounded(), weight: weight)
    }
}

extension CGFloat {
    /// A row height, cover height or column width at the default step, grown with the text size.
    public var grown: CGFloat { (self * TextScale.shared.layout).rounded() }

    /// A fixed iPhone size (a round button, a capsule) at the desk's factor; itself on the iPhone.
    public var kit: CGFloat { (self * TextScale.platform).rounded() }
}

extension View {
    /// The tap area of a round `.kit` button of 44: its circle, and still 44 across under a finger where the desk
    /// draws it at 40. The Mac's pointer keeps to the circle.
    public func kitTouch() -> some View {
        #if os(iOS)
            contentShape(Circle().inset(by: (CGFloat(44).kit - 44) / 2))
        #else
            contentShape(Circle())
        #endif
    }
}

extension View {
    /// A segmented control that heads a pane on the Mac: the system's regular size, as wide as its row. Itself on iPhone.
    @ViewBuilder
    public func wideSegments() -> some View {
        #if os(macOS)
            controlSize(.regular).buttonSizing(.flexible).frame(maxWidth: .infinity)
        #else
            self
        #endif
    }
}

/// Puts the whole app on the chosen text size, whatever the system setting is.
public struct TextSized: ViewModifier {

    public init() {}
    public func body(content: Content) -> some View {
        content.dynamicTypeSize(TextScale.shared.system)
    }
}
