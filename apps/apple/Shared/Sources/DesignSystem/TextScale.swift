import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// The app's own text size, set in Account > Text size and independent of the system setting. Five steps map to
/// Dynamic Type sizes, `.xLarge` by default. Sizes written in the app are the design sizes at `.large` for text under
/// 24 pt and at `.xLarge` for display text and layout metrics, so the default step draws the design's sizes.
/// The Mac draws the iPhone's sizes at 0.9 (mac-spec, Scale) and takes its steps from Dynamic Type's own tables.
@Observable
public final class TextScale: @unchecked Sendable {
    public static let shared = TextScale()
    public static let sizes: [DynamicTypeSize] = [.large, .xLarge, .xxLarge, .xxxLarge, .accessibility1]
    public static let defaultStep = 1
    public static let key = "textSize"
    #if os(macOS)
        public static let platform: CGFloat = 0.9
    #else
        public static let platform: CGFloat = 1
    #endif

    public var step: Int {
        didSet { UserDefaults.standard.set(step, forKey: Self.key) }
    }

    private init() {
        let saved = UserDefaults.standard.object(forKey: Self.key) as? Int ?? Self.defaultStep
        step = min(max(saved, 0), Self.sizes.count - 1)
    }

    public var size: DynamicTypeSize { Self.sizes[step] }

    /// From `.xxxLarge` up, two-column grids become one column and paired buttons stack.
    public var roomy: Bool { step >= 3 }

    /// How much text under 24 pt grows from its `.large` size.
    public var text: CGFloat { Self.platform * Self.points(display: false, size) / Self.points(display: false, Self.written) }

    /// How much display text and layout metrics grow from their default-step size.
    public var display: CGFloat { Self.platform * Self.points(display: true, size) / Self.points(display: true, .xLarge) }

    /// How much a row height, cover height or column width grows from its default-step size.
    public var layout: CGFloat { Self.platform * Self.points(display: false, size) / Self.points(display: false, .xLarge) }

    /// How much a size written in Mac points (mac-spec) grows from the default step.
    public var grow: CGFloat { layout / Self.platform }

    public func font(_ size: CGFloat) -> CGFloat {
        (size * (size >= 24 ? display : text)).rounded()
    }

    private static func points(display: Bool, _ size: DynamicTypeSize) -> CGFloat {
        #if os(iOS)
            let traits = UITraitCollection(preferredContentSizeCategory: category(size))
            return UIFontMetrics(forTextStyle: display ? .title1 : .body).scaledValue(for: 100, compatibleWith: traits)
        #else
            let table: [CGFloat] = display ? [28, 30, 32, 34, 38] : [17, 19, 21, 23, 28]
            return table[sizes.firstIndex(of: size) ?? defaultStep]
        #endif
    }

    /// The step the app's text sizes are written at: `.large` on iPhone and iPad; on the Mac the default step, so a
    /// written size draws at 0.9 there.
    #if os(macOS)
        private static let written = DynamicTypeSize.xLarge
    #else
        private static let written = DynamicTypeSize.large
    #endif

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

    /// A fixed iPhone size (a round button, a capsule) on the Mac's 0.9 scale; itself on iPhone and iPad.
    public var kit: CGFloat { (self * TextScale.platform).rounded() }
}

extension View {
    /// A segmented control that heads a pane on the Mac: the largest system size, as wide as its row. Itself on iPhone.
    @ViewBuilder
    public func wideSegments() -> some View {
        #if os(macOS)
            controlSize(.extraLarge).buttonSizing(.flexible).frame(maxWidth: .infinity)
        #else
            self
        #endif
    }
}

/// Puts the whole app on the chosen text size, whatever the system setting is.
public struct TextSized: ViewModifier {

    public init() {}
    public func body(content: Content) -> some View {
        content.dynamicTypeSize(TextScale.shared.size)
    }
}
