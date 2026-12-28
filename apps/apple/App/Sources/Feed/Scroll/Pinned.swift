import SwiftUI

extension Transaction {
    @Entry var kept: Animation?
    /// Something in the feed unfolds or folds, or the box under it changes in the same step: the page makes room for it in
    /// the same movement.
    @Entry var unfolds = false
    /// Something in the feed comes, leaves or changes: its rows ride for it, and the page has its new height at once.
    @Entry var feeds = false
    /// The page gets wider or narrower, and all words in it their new lines at once.
    @Entry var breaks = false

    @MainActor static var page: Self {
        var moves = Self(animation: .settle)
        moves.unfolds = true
        return moves
    }

    @MainActor static var feed: Self {
        var moves = Self(animation: .settle)
        moves.feeds = true
        return moves
    }
}

extension View {
    /// The page moves as a whole when this changes: what stands under it changes in the same step.
    func pages(with what: some Equatable) -> some View {
        transaction(value: what) {
            $0.animation = .settle
            $0.unfolds = true
        }
    }

    /// Stands at its new place at once when `on` says so, whatever moves the page around it. What is inside keeps its own
    /// animations.
    func pinned(_ on: @escaping (Transaction) -> Bool) -> some View { unpinned().pins(on) }

    /// Moves and grows at once when `on` says so, and what is inside does too, down to where it is `unpinned`.
    func pins(_ on: @escaping (Transaction) -> Bool) -> some View {
        geometryGroup()
            .transaction {
                if let moves = $0.animation { $0.kept = moves }
                if on($0) { $0.animation = nil }
            }
    }

    func unpinned() -> some View { transaction { $0.animation = $0.kept } }
}
