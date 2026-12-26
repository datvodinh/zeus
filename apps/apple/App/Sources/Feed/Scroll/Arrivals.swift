import AppRules
import DesignSystem
import SwiftUI

/// The rows of a feed that go together (`FeedArrivals`), and how each of them starts.
@MainActor
final class Arrivals {
    struct Start {
        let ride: FeedRide
        let animation: Animation
    }

    typealias Goes = ([Start]) -> Void

    private var rule = FeedArrivals(gap: FeedStand.gap)
    private var held: [String: (new: Bool, goes: Goes)] = [:]
    private var waits: Task<Void, Never>?
    private let began = ContinuousClock.now

    private var time: Double { (ContinuousClock.now - began) / .seconds(1) }

    /// All that the rows are on their way for. What is drawn only now goes for that too, from where it would be by now.
    var joined: [Start] { rule.joined(at: time).map { Start(ride: $0.ride, animation: animation($0.ride, for: $0.seconds)) } }

    func open(_ ids: [String]) { rule.open(ids) }

    /// What still waits stands at its place.
    func closes() {
        rule.closes()
        guard waits != nil else { return }
        waits?.cancel()
        go(0)
    }

    func isNew(_ id: String) -> Bool { rule.isNew(id) }

    func draws(_ ids: [String]) { rule.draws(ids) }

    func leaves(_ id: String) { rule.leaves(id) }

    func shows(_ id: String) { rule.shows(id) }

    func moves(_ id: String, _ was: FeedRide.Place?, _ now: FeedRide.Place, page: Double, goes: @escaping Goes) {
        switch rule.moves(id, was, now, page: page, at: time) {
        case .goes(let ride): goes([Start(ride: ride, animation: animation(ride))])
        case .waits(let all):
            held[id] = (was == nil, goes)
            guard all || waits == nil else { return }
            waits?.cancel()
            waits = Task {
                if !all { try? await Task.sleep(for: .seconds(FeedArrivals.patience)) }
                if !Task.isCancelled { go(page) }
            }
        }
    }

    private func go(_ page: Double) {
        let (rows, before) = (held.values, joined)
        (held, waits) = ([:], nil)
        let start = rule.go(page: page, at: time).map { [Start(ride: $0, animation: animation($0))] } ?? []
        for row in rows { row.goes(row.new ? before + start : start) }
    }

    private func animation(_ ride: FeedRide, for seconds: Double = 0) -> Animation { .going(ride.long ? .page : .settle, for: seconds) }
}
