import DesignSystem
import SwiftUI

/// The feed row a search found. Each find is a new value, so finding the same message again marks it again.
struct FoundRow: Equatable {
    let id: String
    let nonce = UUID()
}

extension EnvironmentValues {
    @Entry var foundRow: FoundRow?
}

/// The found-message fill (prototype, "A found message"): white at 13%, as a selected sidebar row, behind the row,
/// held while the scroll lands and then fading out over 1.5 s.
struct FoundMark: ViewModifier {
    @Environment(\.foundRow) private var found
    let id: String
    @State private var shown = 0.0

    func body(content: Content) -> some View {
        content
            .background {
                RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .fill(Theme.overlay(0.13))
                    .padding(EdgeInsets(top: -4, leading: -8, bottom: -4, trailing: -8))
                    .opacity(shown)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
            .task(id: found) {
                guard found?.id == id else { return }
                shown = 1
                try? await Task.sleep(for: .milliseconds(400))
                withAnimation(.easeOut(duration: 1.5)) { shown = 0 }
            }
    }
}

/// Scrolls a feed to a found row, in the middle. Rows are laid out lazily, so the first jump lands on an estimate
/// and the second on the row itself.
struct RevealScroll: ViewModifier {
    let proxy: ScrollViewProxy
    let id: String?
    let done: (String) -> Void

    func body(content: Content) -> some View {
        content.task(id: id) {
            guard let id else { return }
            try? await Task.sleep(for: .milliseconds(100))
            proxy.scrollTo(id, anchor: .center)
            try? await Task.sleep(for: .milliseconds(150))
            guard !Task.isCancelled else { return }
            withAnimation(.snappy(duration: 0.25)) { proxy.scrollTo(id, anchor: .center) }
            done(id)
        }
    }
}
