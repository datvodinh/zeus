import DesignSystem
import SwiftUI

struct FadesOut<Content: View>: View {
    let on: Bool
    var moves: Animation?
    @ViewBuilder let content: Content
    @State private var stays = false

    var body: some View {
        if on || stays {
            content
                .opacity(on ? 1 : 0)
                .allowsHitTesting(on)
                .animation(.fade, value: on)
                .task(id: on) {
                    if !on { try? await Task.sleep(for: .seconds(0.18)) }
                    if !Task.isCancelled { withAnimation(moves) { stays = on } }
                }
        }
    }
}
