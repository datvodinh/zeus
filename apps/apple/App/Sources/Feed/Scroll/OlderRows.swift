import AppRules
import DesignSystem
import SwiftUI
import Synchronization

/// The rows of a long feed before its last screens. A few around what is on screen are drawn, each at the place its
/// heights give it (`FeedShelf`).
struct OlderRows<Row: Identifiable, Drawn: View>: View where Row.ID == String {
    private struct One: Identifiable {
        let id: String
        let at: Int
    }

    @Environment(\.feedStand) private var stand
    let rows: ArraySlice<Row>
    let lines: (Row) -> Int
    let row: (Row) -> Drawn
    @State private var keeper = ShelfKeeper()
    @State private var beat = 0

    var body: some View {
        let shelf = keeper.takes(rows.map(\.id), scale: TextScale.shared.factor) { lines(rows[$0]) }
        ShelfLayout(beat: beat, shelf: shelf, laid: keeper.laid) {
            ForEach(keeper.shown.map { One(id: rows[$0].id, at: $0) }) { one in
                Group {
                    if one.at == keeper.unseen { row(rows[one.at]).hidden().accessibilityHidden(true) } else { row(rows[one.at]) }
                }
                .layoutValue(key: ShelfPlace.self, value: one.at)
            }
        }
        .onGeometryChange(for: CGFloat.self) {
            ($0.bounds(of: .named(FeedStand.column))?.maxY ?? 0) - $0.size.height
        } action: {
            keeper.stands(over: $0)
        }
        .onAppear {
            guard let stand else { return }
            keeper.starts(stand) {
                var quiet = Transaction()
                quiet.disablesAnimations = true
                withTransaction(quiet) { beat += 1 }
            }
        }
        .onDisappear { keeper.stops() }
    }
}

private struct ShelfPlace: LayoutValueKey {
    static let defaultValue = 0
}

private struct ShelfLayout: Layout {
    let beat: Int
    let shelf: FeedShelf<String>
    let laid: LaidShelf

    func makeCache(subviews: Subviews) -> FeedShelf<String>? { nil }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout FeedShelf<String>?) -> CGSize {
        let wide = proposal.width.flatMap { $0.isFinite ? $0 : nil } ?? shelf.wide
        let now = lays(wide, subviews)
        cache = now
        return CGSize(width: wide, height: max(0, now.room))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout FeedShelf<String>?) {
        let now = cache.flatMap { $0.wide == bounds.width ? $0 : nil } ?? lays(bounds.width, subviews)
        laid.keeps(now)
        for view in subviews {
            let at = CGPoint(x: bounds.minX, y: bounds.minY + now.top(view[ShelfPlace.self]))
            view.place(at: at, anchor: .topLeading, proposal: ProposedViewSize(width: bounds.width, height: nil))
        }
    }

    private func lays(_ wide: Double, _ subviews: Subviews) -> FeedShelf<String> {
        guard wide > 0 else { return shelf }
        var now = shelf
        now.widens(to: wide)
        now.learns(subviews.map { (at: $0[ShelfPlace.self], high: $0.sizeThatFits(ProposedViewSize(width: wide, height: nil)).height) })
        return now
    }
}

/// What the last layout found out: SwiftUI may lay out beside the main thread.
private final class LaidShelf: Sendable {
    private let last = Mutex<FeedShelf<String>?>(nil)

    func keeps(_ shelf: FeedShelf<String>) { last.withLock { $0 = shelf } }

    func takes() -> FeedShelf<String>? {
        last.withLock { last in
            defer { last = nil }
            return last
        }
    }
}

@MainActor
private final class ShelfKeeper {
    private static let rests = Duration.milliseconds(250)
    private static let pause = Duration.milliseconds(24)
    private static let most = 80

    let laid = LaidShelf()
    private(set) var unseen: Int?
    private var shelf = FeedShelf<String>(gap: FeedStand.gap)
    private var scale: CGFloat = 1
    private var under: CGFloat = 0
    private var wanted: String?
    private var moved = ContinuousClock.now
    private var tidy: Task<Void, Never>?
    private var shift: CGFloat?
    private weak var stand: FeedStand?
    private var redraw: () -> Void = {}

    /// The rows to draw: those around the screen, one that search wants to go to, and one laid out only for its height.
    var shown: [Int] {
        let far = [unseen, wanted.flatMap(shelf.ids.firstIndex)].compactMap(\.self).filter { !shelf.drawn.contains($0) }
        return Set(far).union(shelf.drawn).sorted()
    }

    func takes(_ ids: [String], scale: CGFloat, lines: (Int) -> Int) -> FeedShelf<String> {
        merge()
        if scale != self.scale { shelf.doubts() }
        self.scale = scale
        if ids != shelf.ids {
            unseen = nil
            shelf.takes(ids) { Double(lines($0)) * Kit.pick(20, pad: 18, mac: 17) }
            tidies()
        }
        return shelf
    }

    func starts(_ stand: FeedStand, redraw: @escaping () -> Void) {
        self.stand = stand
        self.redraw = redraw
        stand.sees = { [weak self] in self?.sees() }
        stand.wants = { [weak self] in self?.wants($0) ?? false }
        sees()
    }

    func stops() {
        tidy?.cancel()
        tidy = nil
        stand?.sees = nil
        stand?.wants = nil
        stand = nil
    }

    func stands(over under: CGFloat) {
        self.under = under
        sees()
    }

    /// Draws a row that may be far away, so that the feed can go there. Says whether it was not drawn yet.
    private func wants(_ id: String) -> Bool {
        guard let at = shelf.ids.firstIndex(of: id), !shelf.drawn.contains(at) else { return false }
        wanted = id
        redraw()
        return true
    }

    private func sees() {
        moved = .now
        if let shift {
            self.shift = nil
            stand?.shifts(by: shift)
        }
        merge()
        if looks() {
            tell("sees")
            redraw()
        }
        tidies()
    }

    private func tell(_ why: String) {
        Trial.says("\(why): draws \(shelf.drawn) of \(shelf.ids.count), unseen \(unseen ?? -1), room \(shelf.room), slack \(shelf.slack)")
    }

    private func merge() { if let now = laid.takes() { shelf.takes(over: now) } }

    private func looks() -> Bool {
        guard let seen = stand?.seen else { return false }
        let low = Double(seen.left - seen.low - under)
        let sight = FeedShelf<String>.Sight(low: low, high: low + Double(seen.tall))
        shelf.holds(sight)
        return shelf.draws(sight, ahead: Double(seen.tall) * 0.8)
    }

    private func tidies() {
        guard tidy == nil, stand != nil else { return }
        tidy = Task { [weak self] in
            var tries = 0
            while !Task.isCancelled, let rest = self?.rest {
                try? await Task.sleep(for: rest)
                guard !Task.isCancelled, let self else { return }
                guard self.rest <= Self.pause else { continue }
                let was = unseen
                guard step() else { break }
                tries = unseen != nil && unseen == was ? tries + 1 : 0
                if tries > 4 { break }
            }
            guard !Task.isCancelled else { return }
            self?.tidy = nil
        }
    }

    private var rest: Duration { max(Self.pause, Self.rests - (.now - moved)) }

    /// One step of what is left to do while the feed rests. False once nothing is.
    private func step() -> Bool {
        merge()
        if looks() {
            redraw()
            return true
        }
        let next = shelf.unsure(within: Self.most)
        if next != nil || unseen != nil {
            unseen = next
            tell("learns")
            redraw()
            return true
        }
        return settles()
    }

    /// Gives the rows the room they need. At its end the feed stays there by itself. Near its top it is moved along:
    /// too little room there would keep the first rows out of reach.
    private func settles() -> Bool {
        guard abs(shelf.slack) > 0.01, let seen = stand?.seen else { return false }
        let atEnd = seen.left <= 1
        guard atEnd || shelf.whole - Double(seen.left - under + seen.tall) < 2 * Double(seen.tall) else { return false }
        if !atEnd { shift = -shelf.slack }
        tell(atEnd ? "settles at the end" : "settles near the top")
        shelf.settles()
        redraw()
        return false
    }
}
