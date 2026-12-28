import AppRules
import DesignSystem
import SwiftUI

/// The gray of the strip of icons and of the list beside it. It is round, stands at the window's edge and ends as far above the
/// window's foot as the card on the other side (`FloatingPane`).
@MainActor
enum SideGround {
    static var gap: CGFloat { FloatingPane.edge }
    /// What the gap takes from the columns of an iPad, which go on to the foot of the screen. On a Mac they end with the gray.
    static var lift: CGFloat { Kit.pick(0, pad: gap, mac: 0) }
    static var round: SideRound { Kit.pick(.pad, pad: .pad, mac: .mac) }
    static var strip: CGFloat { CGFloat(Kit.pick(DeskColumns.pad, pad: .pad, mac: .mac).strip) }
}

struct SideRound: Sendable {
    static let mac = Self(corner: 16, low: 21)
    static let pad = Self(corner: 20, low: 24)

    let corner: CGFloat
    /// The corner at the window's own.
    let low: CGFloat

    func shape(top: CGFloat = 0) -> UnevenRoundedRectangle {
        UnevenRoundedRectangle(bottomLeadingRadius: low, bottomTrailingRadius: corner, topTrailingRadius: top, style: .circular)
    }
}

/// The list's gray goes from the top of the window down, also under the strip, and the list comes and goes with it. It cuts
/// nothing: glass and what blurs in a list do not see through a mask what lies behind it.
struct ListGround: ViewModifier {
    func body(content: Content) -> some View {
        let round = SideGround.round
        content
            .background { Theme.panel.mask { round.shape().padding(.bottom, SideGround.gap) }.ignoresSafeArea(edges: .bottom) }
            .overlay {
                Along(round: round, strip: SideGround.strip)
                    .stroke(Theme.seam, lineWidth: Seam.wide)
                    .padding(.bottom, SideGround.gap)
                    .ignoresSafeArea(edges: .bottom)
                    .allowsHitTesting(false)
            }
    }

    /// Down, round the lower corner and along the foot to where the strip's own line comes down.
    private struct Along: Shape {
        let round: SideRound
        let strip: CGFloat

        nonisolated func path(in rect: CGRect) -> Path {
            let half = Seam.wide / 2
            let radius = round.corner + half
            let (side, foot) = (rect.maxX + half, rect.maxY + half)
            return Path { path in
                path.move(to: CGPoint(x: side, y: rect.minY))
                path.addLine(to: CGPoint(x: side, y: foot - radius))
                path.addArc(tangent1End: CGPoint(x: side, y: foot), tangent2End: CGPoint(x: side - radius, y: foot), radius: radius)
                path.addLine(to: CGPoint(x: rect.minX + strip - round.corner, y: foot))
            }
        }
    }
}

/// The rows of an iPad's list go no further than its gray. Above something at the foot they end where they stand.
struct RowsToTheGround: ViewModifier {
    let last: Bool

    func body(content: Content) -> some View {
        content.mask {
            UnevenRoundedRectangle(bottomTrailingRadius: last ? SideGround.round.corner : 0, style: .circular)
                .padding(.bottom, last ? SideGround.gap : 0)
                .ignoresSafeArea()
        }
    }
}

/// The strip's gray begins below the window's buttons, or the clock of an iPad, and is round at its top and its foot, also when
/// the list is away. The line around it is there in both.
struct StripGround: ViewModifier {
    let top: CGFloat

    func body(content: Content) -> some View {
        let round = SideGround.round
        let room = EdgeInsets(top: top, leading: 0, bottom: SideGround.gap, trailing: 0)
        content
            .background { Theme.panel.mask { round.shape(top: round.corner).padding(room) }.ignoresSafeArea(edges: .bottom) }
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
        let round: SideRound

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
