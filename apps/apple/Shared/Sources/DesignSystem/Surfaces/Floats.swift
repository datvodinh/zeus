import SwiftUI

extension View {
    public func floats(in shape: some Shape, touch: Bool = false) -> some View {
        background(Theme.glassLow, in: shape).glassEffect(touch ? .regular.interactive() : .regular, in: shape)
    }
}
