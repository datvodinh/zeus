import AppRules
import DesignSystem
import SwiftUI

struct Rides: ViewModifier {
    @Environment(\.feedStand) private var stand
    let id: String
    let arrivals: Arrivals
    @State private var came: Bool
    @State private var here: Bool
    @State private var place: FeedRide.Place?
    @State private var to: CGFloat = 0
    @State private var at: CGFloat = 0
    @State private var most: CGFloat
    @State private var shows = Double.infinity

    /// A row that is new shows `most` of itself until it stands. The rest then takes its room above the page.
    init(id: String, arrivals: Arrivals, most: CGFloat) {
        let new = arrivals.isNew(id)
        self.id = id
        self.arrivals = arrivals
        _came = State(initialValue: new)
        _here = State(initialValue: !new)
        _most = State(initialValue: new ? most : .infinity)
    }

    func body(content: Content) -> some View {
        Ending(most: most) {
            if came {
                content.modifier(StaysPut()).opacity(here ? 1 : 0).modifier(Behind(to: to, at: at, slot: Slot(most: most, shows: shows)))
            } else {
                content.modifier(StaysPut()).modifier(Behind(to: to, at: at))
            }
        }
        .onGeometryChange(for: FeedRide.Place.self) {
            FeedRide.Place(below: ($0.bounds(of: .named(FeedStand.column))?.maxY ?? 0).rounded(), high: $0.size.height.rounded())
        } action: {
            moved($0)
        }
    }

    private func moved(_ now: FeedRide.Place) {
        let was = place
        place = now
        FeedLog.say("row \(id.suffix(5)) \(was.map { "\($0.below)/\($0.high)" } ?? "new")>\(now.below)/\(now.high) here \(here) rides \(stand?.rides == true) fills \(stand?.fills == true)")
        guard let stand, !stand.fills, was?.below != now.below else { return }
        if was == nil, here {
            guard stand.rides, let (ride, animation) = arrivals.joined else { return }
            to += ride.way
            goes(ride, animation)
        } else if !stand.rides {
            stands()
        } else if let was, here {
            to += now.below - was.below
            shows = min(shows + now.below - was.below, FeedRide.shows(was, now, gap: FeedStand.gap))
            arrivals.moves(id, was, now, page: stand.page) { goes($0, $1) }
        } else {
            if now.high > most - 1 { stand.whole[id] = { [$most, $shows] in ($most.wrappedValue, $shows.wrappedValue) = (.infinity, .infinity) } }
            arrivals.moves(id, nil, now, page: stand.page) { comes($0, $1) }
        }
    }

    private func comes(_ ride: FeedRide, _ animation: Animation) {
        FeedLog.say("  comes \(id.suffix(5)) way \(ride.way) leaps \(ride.leaps)")
        if !ride.leaps { to += ride.way }
        shows = place.map { ride.shows($0, gap: FeedStand.gap) } ?? .infinity
        withAnimation(ride.leaps ? nil : shows < .infinity ? .fade : .settle) { here = true }
        goes(ride, animation)
    }

    private func goes(_ ride: FeedRide, _ animation: Animation) {
        FeedLog.say("  goes \(id.suffix(5)) way \(ride.way) to \(to) at \(at)")
        guard let stand, stand.rides, !ride.leaps else {
            stands()
            return
        }
        #if DEBUG && os(iOS)
            if stand.sinceOpenMs < FeedLaying.settleMs, abs(ride.way) > 8 { ChromeProbe.shared.note("slid \(Int(ride.way)) at \(stand.sinceOpenMs)") }
        #endif
        withAnimation(animation, completionCriteria: .logicallyComplete) {
            at = to
        } completion: {
            lands()
        }
    }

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
        if let place, place.high > most - 1 { stand?.fill() }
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
