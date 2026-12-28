import DesignSystem
import SwiftUI

/// The gray the icons stand on, a shape of its own at the window's edge. It begins below the window's buttons, or the clock of an
/// iPad, and ends as far above the window's foot as the card on the other side (`FloatingPane`). It is the same while the list is
/// there, whose gray goes on behind it from the top of the window to its foot.
struct StripGround: ViewModifier {
    static var gap: CGFloat { FloatingPane.edge }

    let top: CGFloat

    func body(content: Content) -> some View {
        let round = Kit.pick(StripRound.pad, pad: .pad, mac: .mac)
        let room = EdgeInsets(top: top, leading: 0, bottom: Self.gap, trailing: 0)
        content
            .background { Theme.panel.mask { round.shape.padding(room) }.ignoresSafeArea(edges: .bottom) }
            .background {
                Around(round: round)
                    .stroke(Theme.seam, lineWidth: Seam.wide)
                    .padding(room)
                    .ignoresSafeArea(edges: .bottom)
                    .allowsHitTesting(false)
            }
    }

    /// Along the top, down, along the foot and up to the window's edge, in the middle of a line just outside of the ground.
    private struct Around: Shape {
        let round: StripRound

        nonisolated func path(in rect: CGRect) -> Path {
            let half = Seam.wide / 2
            let (radius, low) = (round.corner + half, round.low + half)
            let (top, side, foot, start) = (rect.minY - half, rect.maxX + half, rect.maxY + half, rect.minX - half)
            return Path { path in
                path.move(to: CGPoint(x: rect.minX, y: top))
                path.addLine(to: CGPoint(x: side - radius, y: top))
                path.addArc(tangent1End: CGPoint(x: side, y: top), tangent2End: CGPoint(x: side, y: top + radius), radius: radius)
                path.addLine(to: CGPoint(x: side, y: foot - radius))
                path.addArc(tangent1End: CGPoint(x: side, y: foot), tangent2End: CGPoint(x: side - radius, y: foot), radius: radius)
                path.addArc(tangent1End: CGPoint(x: start, y: foot), tangent2End: CGPoint(x: start, y: foot - low), radius: low)
            }
        }
    }
}

private struct StripRound: Sendable {
    static let mac = Self(corner: 16, low: 21)
    static let pad = Self(corner: 20, low: 24)

    let corner: CGFloat
    /// The corner at the window's own.
    let low: CGFloat

    var shape: UnevenRoundedRectangle {
        UnevenRoundedRectangle(bottomLeadingRadius: low, bottomTrailingRadius: corner, topTrailingRadius: corner, style: .circular)
    }
}
