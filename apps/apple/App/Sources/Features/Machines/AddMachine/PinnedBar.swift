import DesignSystem
import SwiftUI

/// Content that scrolls over a bar that never does: it fades out over the bar's top edge, so nothing shows behind the
/// buttons at the largest Text size.
struct PinnedBar<Content: View, Bar: View>: View {
    var top: CGFloat = 0
    @ViewBuilder let content: Content
    @ViewBuilder let bar: Bar

    var body: some View {
        VStack(spacing: 0) {
            ScrollView {
                content
                    .padding(.bottom, FadeUnder.edge)
                    .frame(maxWidth: .infinity, alignment: .top)
            }
            .scrollBounceBehavior(.basedOnSize)
            .modifier(FadeUnder(top: top))
            bar
        }
    }
}
