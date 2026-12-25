import SwiftUI

extension Transaction {
    @Entry var kept: Animation?
}

/// Stands at its new place at once, whatever moves the page around it. What is inside keeps its own animations.
struct Pinned: ViewModifier {
    func body(content: Content) -> some View {
        content
            .transaction { $0.animation = $0.kept }
            .geometryGroup()
            .transaction {
                $0.kept = $0.animation
                $0.animation = nil
            }
    }
}
