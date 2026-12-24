import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var unfolds: @MainActor (Bool) -> Void = { _ in }
}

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
    @Environment(\.unfolds) private var unfolds
    @Binding var open: Bool
    @ViewBuilder let label: Label

    var body: some View {
        Button {
            unfolds(true)
            Task {
                try? await Task.sleep(for: .milliseconds(20))
                withAnimation(.settle, completionCriteria: .removed) {
                    open.toggle()
                } completion: {
                    unfolds(false)
                }
            }
        } label: {
            label
        }
        .accessibilityValue(open ? "Shown" : "Hidden")
    }
}
