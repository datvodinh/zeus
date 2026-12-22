import Foundation

/// A machine as the tile order sees it.
public struct TileKey: Equatable, Sendable {
    public let id: String
    public let name: String

    public init(id: String, name: String) {
        self.id = id
        self.name = name
    }
}

/// A thread's latest run, as the count of working threads sees it.
public struct ThreadRun: Equatable, Sendable {
    public let id: String
    public let machine: String
    public let inTurn: Bool

    public init(id: String, machine: String, inTurn: Bool) {
        self.id = id
        self.machine = machine
        self.inTurn = inTurn
    }
}

/// Which threads are working on which machine: only a thread in a turn is, not one that was stopped.
public enum MachineWork {
    public static func byMachine(_ runs: [ThreadRun]) -> [String: [String]] {
        var out: [String: [String]] = [:]
        for r in runs where r.inTurn && !r.machine.isEmpty { out[r.machine, default: []].append(r.id) }
        return out
    }
}

/// The Machines page on iPhone and iPad: every machine one tile with one word, in an order that never moves.
public enum MachineTiles {
    public static func word(online: Bool, working: Int, pending: Bool = false) -> String {
        if pending { return "Waiting" }
        if !online { return "Offline" }
        return working > 0 ? "Working" : "Ready"
    }

    /// The machine page's status line.
    public static func line(online: Bool, working: Int) -> String {
        if online, working > 0 { return working == 1 ? "Working on 1 thread" : "Working on \(working) threads" }
        return word(online: online, working: working)
    }

    /// By name, then id, so a state change never moves a tile.
    public static func order(_ keys: [TileKey]) -> [String] {
        keys.sorted {
            let a = $0.name.lowercased()
            let b = $1.name.lowercased()
            return a != b ? a < b : $0.id < $1.id
        }.map(\.id)
    }

    /// One machine fills the width; more go two across, or one at a time at the largest text sizes.
    public static func columns(count: Int, roomy: Bool) -> Int { count <= 1 || roomy ? 1 : 2 }
}

/// The numbers under a machine's picture: CPU and memory in percent, free disk in GB.
public enum LoadWords {
    public static func percent(_ share: Double) -> String? {
        share < 0 ? nil : "\(Int((share * 100).rounded()))"
    }

    public static func freeGB(_ bytes: Int64) -> String? {
        guard bytes >= 0 else { return nil }
        let gb = Double(bytes) / 1_000_000_000
        if gb >= 10 || gb == 0 { return "\(Int(gb.rounded()))" }
        return String(format: "%.1f", gb)
    }
}
