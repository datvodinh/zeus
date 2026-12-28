import SwiftUI

extension View {
    /// `firm` is for glass with small words on it. They stay easy to read over a bright message, and on the page it looks like
    /// any other glass.
    public func floats(in shape: some Shape, touch: Bool = false, firm: Bool = false) -> some View {
        background(firm ? Theme.glassFirm : Theme.glassLow, in: shape).glassEffect(touch ? .regular.interactive() : .regular, in: shape)
    }
}
