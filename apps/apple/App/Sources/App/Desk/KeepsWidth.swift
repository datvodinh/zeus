import SwiftUI

/// What is at least `least` wide only moves when its room gets wider or narrower, and stays in the middle. It is laid out
/// once, when that is over. On a Mac the room of a page does the same (`Room`).
struct KeepsWidth: ViewModifier {
    private final class Over {
        var task: Task<Void, Never>?
    }

    let least: CGFloat
    @State private var settled = 0
    @State private var over = Over()

    func body(content: Content) -> some View {
        Middle(least: least, settled: settled) { content }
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

    private struct Middle: Layout {
        struct Stand {
            var width: CGFloat = 0
            var settled = 0
        }

        let least: CGFloat
        let settled: Int

        func makeCache(subviews: Subviews) -> Stand { Stand() }

        func updateCache(_ stand: inout Stand, subviews: Subviews) {}

        func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout Stand) -> CGSize {
            if let width = proposal.width, let height = proposal.height { return CGSize(width: width, height: height) }
            return subviews.first?.sizeThatFits(proposal) ?? .zero
        }

        func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache stand: inout Stand) {
            if stand.settled != settled || min(stand.width, bounds.width) < least { stand = Stand(width: bounds.width, settled: settled) }
            let middle = CGPoint(x: bounds.midX, y: bounds.midY)
            subviews.first?.place(at: middle, anchor: .center, proposal: ProposedViewSize(width: stand.width, height: bounds.height))
        }
    }
}
