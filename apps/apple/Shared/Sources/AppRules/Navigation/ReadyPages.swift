/// The pages that stay built behind the one you see, so that going back to one of them shows it at once
/// (docs/product/apps.md, The Mac window).
public struct ReadyPages<ID: Hashable & Sendable>: Sendable {
    public struct Page: Identifiable, Equatable, Sendable {
        public let id: ID
        /// The turn it was built in. A later one lies lower: the page that leaves fades away over the one that comes.
        public let turn: Int
    }

    /// In the order they were built in, which never changes: a page that moved among the others would be laid out again.
    public private(set) var pages: [Page] = []
    /// Whether the page you see was ready before you went to it.
    public private(set) var stood = false
    private var shown: ID?
    /// The one you saw last is last. One that you have not seen yet goes first.
    private var seen: [ID] = []
    private let behind: Int

    /// `behind` is how many pages stay ready beside the one you see.
    public init(behind: Int) { self.behind = max(0, behind) }

    /// You are on this page now, or on none of these. A page that is not in `all` any more goes.
    public mutating func turn(to id: ID?, at turn: Int, of all: [ID]) {
        let there = Set(all)
        drop { !there.contains($0) && $0 != id }
        if id != shown {
            stood = pages.contains { $0.id == id }
            shown = id
        }
        guard let id else {
            makeRoom()
            return
        }
        if !pages.contains(where: { $0.id == id }) { pages.append(Page(id: id, turn: turn)) }
        if seen.last != id {
            seen.removeAll { $0 == id }
            seen.append(id)
        }
        makeRoom()
    }

    /// Builds one more page before you ask for it, as long as no page has to leave for it.
    public mutating func readies(_ id: ID, at turn: Int) {
        guard !pages.contains(where: { $0.id == id }), pages.count(where: { $0.id != shown }) < behind else { return }
        pages.append(Page(id: id, turn: turn))
        seen.insert(id, at: 0)
    }

    private mutating func makeRoom() {
        while pages.count(where: { $0.id != shown }) > behind, let last = seen.first(where: { $0 != shown }) {
            drop { $0 == last }
        }
    }

    private mutating func drop(_ gone: (ID) -> Bool) {
        pages.removeAll { gone($0.id) }
        seen.removeAll(where: gone)
    }
}
