import AppRules
import DesignSystem
import SwiftUI

@MainActor
final class Arrivals {
    private var seen: Set<String>?

    func open(_ ids: [String]) { if seen == nil { seen = Set(ids) } }

    func isNew(_ id: String) -> Bool { seen.map { !$0.contains(id) } ?? false }

    func saw(_ id: String) { seen?.insert(id) }
}

struct Rides: ViewModifier {
    private struct Place: Equatable {
        let below: CGFloat
        let high: CGFloat
    }

    @Environment(\.feedStand) private var stand
    let id: String
    let arrivals: Arrivals
    @State private var here: Bool
    @State private var place: Place?
    @State private var to: CGFloat = 0
    @State private var at: CGFloat = 0

    init(id: String, arrivals: Arrivals) {
        self.id = id
        self.arrivals = arrivals
        _here = State(initialValue: !arrivals.isNew(id))
    }

    func body(content: Content) -> some View {
        content
            .modifier(StaysPut())
            .opacity(here ? 1 : 0)
            .modifier(Behind(to: to, at: at))
            .onGeometryChange(for: Place.self) {
                Place(below: ($0.bounds(of: .named(FeedStand.column))?.maxY ?? 0).rounded(), high: $0.size.height.rounded())
            } action: {
                moved($0)
            }
    }

    private func moved(_ now: Place) {
        let was = place
        place = now
        if let was {
            if stand?.news != nil { stand?.came = max(stand?.came ?? 0, now.below - was.below) }
            ride(now.below - was.below)
        } else if !here {
            arrivals.saw(id)
            ride(now.high + FeedStand.gap)
            withAnimation(stand?.news == nil ? .settle : nil) { here = true }
        }
    }

    private func ride(_ by: CGFloat) {
        guard by != 0 else { return }
        guard stand?.rides == true else {
            stand?.lays()
            at = to
            return
        }
        to += stand?.way(by) ?? by
        #if DEBUG && os(iOS)
            if let ms = stand?.sinceOpenMs, ms < FeedLaying.settleMs, abs(by) > 8 { ChromeProbe.shared.note("slid \(Int(by)) at \(ms)") }
        #endif
        withAnimation(.settle) { at = to }
    }
}

struct Behind: ViewModifier, Animatable {
    let to: CGFloat
    var at: CGFloat

    nonisolated var animatableData: CGFloat {
        get { at }
        set { at = newValue }
    }

    func body(content: Content) -> some View { content.offset(y: to - at) }
}

/// Draws the way of a feed that drops at once because something in it folded (`FeedLaying.drops`).
struct Lands: ViewModifier {
    let stand: FeedStand
    @State private var to: CGFloat = 0
    @State private var at: CGFloat = 0

    func body(content: Content) -> some View {
        content
            .onGeometryChange(for: CGFloat.self) {
                $0.size.height
            } action: { was, now in
                let by = stand.drops(was, now)
                guard by > 0 else { return }
                to -= by
                withAnimation(.settle) { at = to }
            }
            .modifier(Behind(to: to, at: at))
    }
}

/// Takes its new place at once while the feed's rows ride: they move by themselves.
struct StaysPut: ViewModifier {
    @Environment(\.feedStand) private var stand

    func body(content: Content) -> some View { content.pinned { _ in stand?.rides == true } }
}
