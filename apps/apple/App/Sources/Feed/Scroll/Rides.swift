import AppRules
import DesignSystem
import SwiftUI

struct Rides: ViewModifier {
    private struct Seen: Equatable {
        let looks: Int
        let place: FeedRide.Place
        let wide: CGFloat

        /// Another width alone is nothing to hear of: at each step of an edge that is dragged every row would.
        static func == (one: Self, other: Self) -> Bool { one.looks == other.looks && one.place == other.place }
    }

    /// What of the row is not drawn. As state it would be a change of the page for each row that finds a new place.
    private final class Way {
        var place: FeedRide.Place?
        var starts = 0
    }

    @Environment(\.feedStand) private var stand
    let id: String
    let arrivals: Arrivals
    private let cuts: Bool
    @State private var came: Bool
    @State private var here: Bool
    @State private var way = Way()
    @State private var to: CGFloat = 0
    @State private var at: CGFloat = 0
    @State private var most: CGFloat
    @State private var shows = Double.infinity

    /// A row that is new shows `most` of itself until it stands. The rest then takes its room above the page. The
    /// mascot's line has nothing under it that it could lie over, and shows whole.
    init(id: String, arrivals: Arrivals, most: CGFloat? = nil) {
        let new = arrivals.isNew(id)
        self.id = id
        self.arrivals = arrivals
        cuts = most != nil
        _came = State(initialValue: new)
        _here = State(initialValue: !new)
        _most = State(initialValue: new ? most ?? .infinity : .infinity)
    }

    func body(content: Content) -> some View {
        let looks = stand?.looks.times ?? 0
        Ending(most: most) {
            if came {
                content.modifier(StaysPut()).opacity(here ? 1 : 0)
                    .modifier(Behind(to: to, at: at, slot: cuts ? Slot(most: most, shows: shows) : nil))
            } else {
                content.modifier(StaysPut()).modifier(Behind(to: to, at: at))
            }
        }
        .onGeometryChange(for: Seen.self) { [looks] in
            let feed = $0.bounds(of: .named(FeedStand.column)) ?? .zero
            return Seen(looks: looks, place: FeedRide.Place(below: feed.maxY.rounded(), high: $0.size.height.rounded()), wide: feed.width)
        } action: { was, now in
            stand?.takes(width: now.wide)
            if was.looks != now.looks { logged("R", "\(stand?.number ?? 0) \(id.suffix(5)) looks, stands at \(Int(now.place.below))") }
            if way.place == nil || was.looks == now.looks { moved(now.place) } else { way.place = now.place }
        }
    }

    private func moved(_ now: FeedRide.Place) {
        let was = way.place
        way.place = now
        let from = was.map { "\(Int($0.below))/\(Int($0.high))" } ?? "new"
        logged("R", "\(stand?.number ?? 0) \(id.suffix(5)) \(from) \(Int(now.below))/\(Int(now.high)) to \(Int(to)) at \(Int(at)), \(stand?.word ?? "")")
        guard let stand, !stand.fills, was?.below != now.below else { return }
        if was == nil, here {
            if stand.rides { joins(arrivals.joined) }
        } else if !stand.rides {
            stands()
        } else if let was, here {
            to += now.below - was.below
            shows = min(shows + now.below - was.below, FeedRide.shows(was, now, gap: FeedStand.gap))
            arrivals.moves(id, was, now, page: stand.page) { $0.forEach(goes) }
        } else {
            if now.high > most - 1 { stand.whole[id] = { [$most, $shows] in ($most.wrappedValue, $shows.wrappedValue) = (.infinity, .infinity) } }
            arrivals.moves(id, nil, now, page: stand.page) { comes($0) }
        }
    }

    private func comes(_ all: [Arrivals.Start]) {
        guard let ride = all.last?.ride, !ride.leaps else {
            here = true
            stands()
            return
        }
        shows = way.place.map { ride.shows($0, gap: FeedStand.gap) } ?? .infinity
        withAnimation(shows < .infinity ? .fade : .settle) { here = true }
        joins(all)
    }

    private func joins(_ all: [Arrivals.Start]) {
        for start in all {
            to += start.ride.way
            goes(start)
        }
    }

    private func goes(_ start: Arrivals.Start) {
        #if DEBUG && os(iOS)
            notes(start.ride)
        #endif
        logged("Y", "\(id.suffix(5)) goes \(Int(start.ride.way))\(start.ride.leaps ? " leaps" : ""), to \(Int(to)) at \(Int(at))")
        guard let stand, stand.rides, !start.ride.leaps else {
            stands()
            return
        }
        stand.goes()
        way.starts += 1
        let mine = way.starts
        withAnimation(start.animation, completionCriteria: .logicallyComplete) {
            at = to
        } completion: {
            if way.starts == mine { lands() }
        }
    }

    #if DEBUG && os(iOS)
        private func notes(_ ride: FeedRide) {
            guard let stand, stand.rides else { return }
            if ride.leaps {
                ChromeProbe.shared.note("leapt \(Int(ride.way))")
            } else if stand.sinceOpenMs < FeedLaying.settleMs, abs(ride.way) > 8 {
                ChromeProbe.shared.note("slid \(Int(ride.way)) at \(stand.sinceOpenMs)")
            }
        }
    #endif

    private func stands() {
        stand?.lays()
        at = to
        lands()
        guard !here else { return }
        arrivals.shows(id)
        withAnimation(.settle) { here = true }
    }

    private func lands() {
        shows = .infinity
        stand?.whole[id] = nil
        guard most < .infinity else { return }
        if let place = way.place, place.high > most - 1 { stand?.fill() }
        most = .infinity
    }
}

struct Behind: ViewModifier, Animatable {
    let to: CGFloat
    var at: CGFloat
    var slot: Slot?

    nonisolated var animatableData: CGFloat {
        get { at }
        set { at = newValue }
    }

    func body(content: Content) -> some View {
        if let slot {
            content
                .unpinned()
                .offset(y: to - at)
                .clipShape(Slot(most: slot.most, shows: slot.shows, off: to - at))
                .pins { _ in true }
        } else {
            content.offset(y: to - at)
        }
    }
}

/// Takes its new place at once while the feed's rows ride: they move by themselves.
struct StaysPut: ViewModifier {
    @Environment(\.feedStand) private var stand

    func body(content: Content) -> some View { content.pinned { _ in stand?.rides == true } }
}
