import DesignSystem
import SwiftUI

/// Scrolling content that fades out over its bottom edge, where pinned buttons start, and over its first `top` points,
/// which the content leaves free at rest.
struct FadeUnder: ViewModifier {
    static let edge: CGFloat = 20
    var on = true
    var top: CGFloat = 0
    var bottom = edge

    func body(content: Content) -> some View {
        if on {
            content.mask {
                VStack(spacing: 0) {
                    if top > 0 { LinearGradient(colors: [.clear, Theme.mask], startPoint: .top, endPoint: .bottom).frame(height: top) }
                    Theme.mask
                    LinearGradient(colors: [Theme.mask, .clear], startPoint: .top, endPoint: .bottom).frame(height: bottom)
                }
                .ignoresSafeArea(edges: .top)
            }
        } else {
            content
        }
    }
}
