import SwiftUI
#if os(iOS)
import UIKit
#endif

/// The app's own text size, set in Account > Text size and independent of the system setting. Five steps map to
/// Dynamic Type sizes, `.xLarge` by default. Sizes written in the app are the design sizes at `.large` for text under
/// 24 pt and at `.xLarge` for display text and layout metrics, so the default step draws the design's sizes.
@Observable
final class TextScale: @unchecked Sendable {
    static let shared = TextScale()
    static let sizes: [DynamicTypeSize] = [.large, .xLarge, .xxLarge, .xxxLarge, .accessibility1]
    static let defaultStep = 1
    static let key = "textSize"

    var step: Int {
        didSet { UserDefaults.standard.set(step, forKey: Self.key) }
    }

    private init() {
        let saved = UserDefaults.standard.object(forKey: Self.key) as? Int ?? Self.defaultStep
        step = min(max(saved, 0), Self.sizes.count - 1)
    }

    var size: DynamicTypeSize { Self.sizes[step] }

    /// From `.xxxLarge` up, two-column grids become one column and paired buttons stack.
    var roomy: Bool { step >= 3 }

    /// How much text under 24 pt grows from its `.large` size.
    var text: CGFloat { Self.points(display: false, size) / Self.points(display: false, .large) }

    /// How much display text and layout metrics grow from their default-step size.
    var display: CGFloat { Self.points(display: true, size) / Self.points(display: true, .xLarge) }

    /// How much a row height, cover height or column width grows from its default-step size.
    var layout: CGFloat { Self.points(display: false, size) / Self.points(display: false, .xLarge) }

    func font(_ size: CGFloat) -> CGFloat {
        (size * (size >= 24 ? display : text)).rounded()
    }

    private static func points(display: Bool, _ size: DynamicTypeSize) -> CGFloat {
        #if os(iOS)
        let traits = UITraitCollection(preferredContentSizeCategory: category(size))
        return UIFontMetrics(forTextStyle: display ? .title1 : .body).scaledValue(for: 100, compatibleWith: traits)
        #else
        return 100
        #endif
    }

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
    static func scaled(size: CGFloat, weight: Font.Weight = .regular, design: Font.Design = .default) -> Font {
        .system(size: TextScale.shared.font(size), weight: weight, design: design)
    }
}

extension CGFloat {
    /// A row height, cover height or column width at the default step, grown with the text size.
    var grown: CGFloat { (self * TextScale.shared.layout).rounded() }
}

/// Puts the whole app on the chosen text size, whatever the system setting is.
struct TextSized: ViewModifier {
    func body(content: Content) -> some View {
        content.dynamicTypeSize(TextScale.shared.size)
    }
}
