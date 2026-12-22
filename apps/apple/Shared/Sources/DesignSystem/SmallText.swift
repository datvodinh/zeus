import SwiftUI

extension Font {
    /// Small secondary text (design system, Type): on the iPhone and iPad never under 14 and never lighter than
    /// medium, so a note under a line stays easy to read. The Mac keeps the size it is given.
    public static func small(_ size: CGFloat, weight: Font.Weight = .regular, design: Font.Design = .default) -> Font {
        #if os(iOS)
            .scaled(size: max(size, 14), weight: weight == .regular ? .medium : weight, design: design)
        #else
            .scaled(size: size, weight: weight, design: design)
        #endif
    }
}

extension Theme {
    /// Chat text is medium on the iPhone and iPad, regular on the Mac.
    /// Extra space between the lines of chat text: about 1.33 of its size on the iPhone and iPad.
    public static var chatLeading: CGFloat {
        #if os(iOS)
            3
        #else
            2
        #endif
    }

    public static var chatWeight: Font.Weight {
        #if os(iOS)
            .medium
        #else
            .regular
        #endif
    }
}
