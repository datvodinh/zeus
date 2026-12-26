import AppRules
import DesignSystem
import SwiftUI

/// The rows of a feed that go together (`FeedArrivals`), and how each of them starts.
@MainActor
final class Arrivals {
    typealias Goes = (FeedRide, Animation) -> Void

    private var rule = FeedArrivals(gap: FeedStand.gap)
    private var held: [String: Goes] = [:]
    private var waits: Task<Void, Never>?
    private let began = ContinuousClock.now

    private var time: Double { (ContinuousClock.now - began) / .seconds(1) }

    func open(_ ids: [String]) { rule.open(ids) }

    func isNew(_ id: String) -> Bool { rule.isNew(id) }

    func draws(_ ids: [String]) { rule.draws(ids) }

    func shows(_ id: String) { rule.shows(id) }

    /// The way of a row that a lazy stack draws while the others are on theirs.
    var joined: (FeedRide, Animation)? { rule.joined(at: time).map { ($0.ride, animation($0.ride, for: $0.seconds)) } }

    func moves(_ id: String, _ was: FeedRide.Place?, _ now: FeedRide.Place, page: Double, goes: @escaping Goes) {
        switch rule.moves(id, was, now, page: page, at: time) {
        case .goes(let ride, let seconds): goes(ride, animation(ride, for: seconds))
        case .waits(let all):
            held[id] = goes
            guard all || waits == nil else { return }
            waits?.cancel()
            waits = Task {
                if !all { try? await Task.sleep(for: .seconds(FeedArrivals.patience)) }
                if all, FeedLog.tries("d") { try? await Task.sleep(for: .milliseconds(4)) }
                if !Task.isCancelled { go(page) }
            }
        }
    }

    private func go(_ page: Double) {
        FeedLog.say("go, \(held.count) rows, page \(page)")
        let rows = held.values
        (held, waits) = ([:], nil)
        guard let ride = rule.go(page: page, at: time) else { return }
        for goes in rows { goes(ride, animation(ride)) }
    }

    private func animation(_ ride: FeedRide, for seconds: Double = 0) -> Animation { .going(ride.long ? .page : .settle, for: seconds) }
}
