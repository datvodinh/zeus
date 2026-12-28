import DesignSystem
import SwiftUI

private struct Upright: Shape {
    func path(in rect: CGRect) -> Path { Path(rect.insetBy(dx: -40, dy: 0)) }
}

private struct Across: Shape {
    func path(in rect: CGRect) -> Path { Path(rect.insetBy(dx: 0, dy: -400)) }
}

extension View {
    /// Cuts what goes over the top or the foot.
    func clippedHigh() -> some View { clipShape(Upright()) }
    /// Cuts what goes over the sides.
    func clippedAside() -> some View { clipShape(Across()) }
}

struct Unfold<Content: View>: View {
    let open: Bool
    var gap: CGFloat = 0
    @ViewBuilder let content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if open {
                content.padding(.top, gap).transition(.opacity)
            }
        }
        .frame(maxWidth: .infinity, alignment: .topLeading)
        .clippedHigh()
    }
}

struct FoldButton<Label: View>: View {
    @Environment(\.feedStand) private var stand
    @Binding var open: Bool
    @ViewBuilder let label: Label

    var body: some View {
        Button {
            stand?.unfolds(true)
            Task {
                try? await Task.sleep(for: .milliseconds(20))
                var fold = Transaction.page
                fold.addAnimationCompletion(criteria: .removed) { stand?.unfolds(false) }
                withTransaction(fold) { open.toggle() }
            }
        } label: {
            label
        }
        .accessibilityValue(open ? "Shown" : "Hidden")
    }
}
