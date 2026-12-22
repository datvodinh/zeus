import DesignSystem
import SwiftUI

/// The corners of a bubble that sits on the right (design system 46): round, with the one under its tail sharper.
enum BubbleShape {
    static let told = UnevenRoundedRectangle(
        topLeadingRadius: 21, bottomLeadingRadius: 21, bottomTrailingRadius: 7, topTrailingRadius: 21, style: .continuous)

    /// Your bubble: the iPhone and iPad's shape, or the Mac's own.
    static var yours: AnyShape {
        Voices.on ? AnyShape(told) : AnyShape(RoundedRectangle(cornerRadius: Theme.R.bubble, style: .continuous))
    }
}
