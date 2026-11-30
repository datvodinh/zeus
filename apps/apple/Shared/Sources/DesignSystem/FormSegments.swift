import SwiftUI

extension View {
    /// A segmented control that is a form's field: 44 tall, as wide as its group.
    public func formSegments() -> some View {
        pickerStyle(.segmented)
            .labelsHidden()
            .controlSize(.extraLarge)
            .wideSegments()
            .frame(minHeight: CGFloat(44).kit)
    }
}
