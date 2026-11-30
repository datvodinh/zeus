import SwiftUI

/// Scrolling content that fades out over its bottom edge, where pinned buttons start.
struct FadeUnder: ViewModifier {
    static let edge: CGFloat = 20
    var on = true

    func body(content: Content) -> some View {
        if on {
            content.mask {
                VStack(spacing: 0) {
                    Color.black
                    LinearGradient(colors: [.black, .clear], startPoint: .top, endPoint: .bottom).frame(height: Self.edge)
                }
                .ignoresSafeArea(edges: .top)
            }
        } else {
            content
        }
    }
}
