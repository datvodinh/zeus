import DesignSystem
import SwiftUI

/// The gray the icons stand on, a shape of its own, straight at the window's edge and round at its other side. It begins below the window's buttons, or the clock of an
/// iPad, and ends as far above the window's foot as the card on the other side (`FloatingPane`). It is the same while the list is
/// there, whose gray goes on behind it from the top of the window to its foot.
struct StripGround: ViewModifier {
    static var gap: CGFloat { FloatingPane.edge }

    let top: CGFloat

    func body(content: Content) -> some View {
        let corner: CGFloat = Kit.pick(20, pad: 20, mac: 16)
        let ground = UnevenRoundedRectangle(bottomTrailingRadius: corner, topTrailingRadius: corner, style: .circular)
        let room = EdgeInsets(top: top, leading: 0, bottom: Self.gap, trailing: 0)
        content
            .background { Theme.panel.mask { ground.padding(room) }.ignoresSafeArea(edges: .bottom) }
            .background {
                Around(corner: corner)
                    .stroke(Theme.seam, lineWidth: Seam.wide)
                    .padding(room)
                    .ignoresSafeArea(edges: .bottom)
                    .allowsHitTesting(false)
            }
    }

    /// Along the top, down and along the foot to the window's edge, in the middle of a line just outside of the ground.
    private struct Around: Shape {
        let corner: CGFloat

        nonisolated func path(in rect: CGRect) -> Path {
            let half = Seam.wide / 2
            let radius = corner + half
            let (top, side, foot) = (rect.minY - half, rect.maxX + half, rect.maxY + half)
            return Path { path in
                path.move(to: CGPoint(x: rect.minX, y: top))
                path.addLine(to: CGPoint(x: side - radius, y: top))
                path.addArc(tangent1End: CGPoint(x: side, y: top), tangent2End: CGPoint(x: side, y: top + radius), radius: radius)
                path.addLine(to: CGPoint(x: side, y: foot - radius))
                path.addArc(tangent1End: CGPoint(x: side, y: foot), tangent2End: CGPoint(x: side - radius, y: foot), radius: radius)
                path.addLine(to: CGPoint(x: rect.minX, y: foot))
            }
        }
    }
}
