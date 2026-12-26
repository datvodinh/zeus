import SwiftUI

extension Transaction {
    @Entry var kept: Animation?
    /// Something in the feed unfolds or folds: the page makes room for it in the same movement.
    @Entry var unfolds = false
}

extension View {
    /// Stands at its new place at once when `on` says so, whatever moves the page around it. What is inside keeps its own
    /// animations.
    func pinned(_ on: @escaping (Transaction) -> Bool) -> some View {
        transaction { $0.animation = $0.kept }
            .geometryGroup()
            .transaction {
                $0.kept = $0.animation
                if on($0) { $0.animation = nil }
            }
    }
}
