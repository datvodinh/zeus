import SwiftUI

extension View {
    @ViewBuilder
    public func region(_ id: String) -> some View {
        #if DEBUG
            overlay(alignment: .topLeading) {
                Color.clear
                    .frame(width: 1, height: 1)
                    .accessibilityElement()
                    .accessibilityLabel(id)
                    .accessibilityIdentifier(id)
            }
        #else
            self
        #endif
    }
}
