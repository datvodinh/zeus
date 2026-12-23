import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var unfolds: @MainActor () -> Void = {}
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
        .clipped()
    }
}

struct FoldButton<Label: View>: View {
    @Environment(\.unfolds) private var unfolds
    @Binding var open: Bool
    @ViewBuilder let label: Label

    var body: some View {
        Button {
            unfolds()
            withAnimation(.settle) { open.toggle() }
        } label: {
            label
        }
        .accessibilityValue(open ? "Shown" : "Hidden")
    }
}
