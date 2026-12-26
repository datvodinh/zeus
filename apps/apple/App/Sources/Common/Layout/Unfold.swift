import DesignSystem
import SwiftUI

private struct Upright: Shape {
    func path(in rect: CGRect) -> Path { Path(rect.insetBy(dx: -40, dy: 0)) }
}

extension View {
    func clippedHigh() -> some View { clipShape(Upright()) }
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
                var fold = Transaction(animation: .settle)
                fold.unfolds = true
                fold.addAnimationCompletion(criteria: .removed) { stand?.unfolds(false) }
                withTransaction(fold) { open.toggle() }
            }
        } label: {
            label
        }
        .accessibilityValue(open ? "Shown" : "Hidden")
    }
}
