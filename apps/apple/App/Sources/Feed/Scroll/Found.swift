import DesignSystem
import SwiftUI

struct FoundRow: Equatable {
    let id: String
    let nonce = UUID()
}

extension EnvironmentValues {
    @Entry var foundRow: FoundRow?
}

private struct Lens: View {
    let shown: Double

    var body: some View {
        Theme.rounded(10)
            .fill(Theme.lens)
            .padding(EdgeInsets(top: -4, leading: -8, bottom: -4, trailing: -8))
            .opacity(shown)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

struct FoundMark: ViewModifier {
    @Environment(\.foundRow) private var found
    let id: String
    @State private var shown = 0.0

    func body(content: Content) -> some View {
        content
            .background { if shown > 0 { Lens(shown: shown) } }
            .task(id: found) {
                guard found?.id == id else { return }
                shown = 1
                try? await Task.sleep(for: .milliseconds(400))
                withAnimation(.easeOut(duration: 1.5)) { shown = 0 }
            }
    }
}

struct FoundFill: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content.background { if on { Lens(shown: 1).transition(.opacity) } }.animation(.fade, value: on)
    }
}

struct RevealScroll: ViewModifier {
    let proxy: ScrollViewProxy
    let stand: FeedStand
    let id: String?
    let key: (String) -> String
    let done: (String) -> Void

    func body(content: Content) -> some View {
        content
            .onAppear { if let id { show(id) } }
            .task(id: id) {
                guard let id else { return }
                try? await Task.sleep(for: .milliseconds(100))
                show(id)
                try? await Task.sleep(for: .milliseconds(150))
                guard !Task.isCancelled else { return }
                withAnimation(.settle) { show(id) }
                done(id)
            }
    }

    private func show(_ id: String) {
        stand.leads()
        proxy.scrollTo(key(id), anchor: .center)
    }
}
