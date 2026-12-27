import AppRules
import SwiftUI

/// What is at least `least` wide only moves when its room gets wider or narrower, and keeps to one side or to the middle.
/// It is laid out once, when that is over. On a Mac the room of a page does the same (`Room`).
struct KeepsWidth: ViewModifier {
    private final class Over {
        var task: Task<Void, Never>?
    }

    let least: CGFloat
    var side = UnitPoint.center
    @State private var settled = 0
    @State private var over = Over()

    func body(content: Content) -> some View {
        Stays(least: least, side: side, settled: settled) { content }
            .onGeometryChange(for: CGFloat.self) {
                $0.size.width
            } action: { was, now in
                guard min(was, now) >= least else { return }
                over.task?.cancel()
                over.task = Task {
                    try? await Task.sleep(for: .milliseconds(600))
                    if !Task.isCancelled { settled += 1 }
                }
            }
    }

    private struct Stays: Layout {
        struct Stand {
            var width: CGFloat = 0
            var settled = 0
        }

        let least: CGFloat
        let side: UnitPoint
        let settled: Int

        func makeCache(subviews: Subviews) -> Stand { Stand() }

        func updateCache(_ stand: inout Stand, subviews: Subviews) {}

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout Stand) -> CGSize {
            if let width = proposal.width, let height = proposal.height { return CGSize(width: width, height: height) }
            return subviews.first?.sizeThatFits(proposal) ?? .zero
        }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache stand: inout Stand) {
            let moves = PageMoves.only(page: Double(stand.width), room: Double(bounds.width), widest: Double(least))
            if !moves || stand.settled != settled { stand = Stand(width: bounds.width, settled: settled) }
            let spot = CGPoint(x: bounds.minX + side.x * bounds.width, y: bounds.midY)
            subviews.first?.place(at: spot, anchor: side, proposal: ProposedViewSize(width: stand.width, height: bounds.height))
        }

        /// SwiftUI would find these by placing the page in a room of any size, and the width it keeps would be gone.
        func explicitAlignment(of _: HorizontalAlignment, in _: CGRect, proposal _: ProposedViewSize, subviews _: Subviews, cache _: inout Stand) -> CGFloat? { nil }

        func explicitAlignment(of _: VerticalAlignment, in _: CGRect, proposal _: ProposedViewSize, subviews _: Subviews, cache _: inout Stand) -> CGFloat? { nil }
    }
}
