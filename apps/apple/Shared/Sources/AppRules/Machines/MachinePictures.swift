import Foundation

/// Where the pictures of a computer's own screen stand, as its row says (`ScreenSnapshots`).
public struct SnapshotFacts: Equatable, Sendable {
    public let state: String
    public let reason: String
    public let stillMs: Int64

    public init(state: String, reason: String, stillMs: Int64) {
        self.state = state
        self.reason = reason
        self.stillMs = stillMs
    }
}

/// An agent's thread that has a desktop on the machine.
public struct PictureThread: Equatable, Sendable {
    public let id: String
    public let updatedMs: Int64

    public init(id: String, updatedMs: Int64) {
        self.id = id
        self.updatedMs = updatedMs
    }
}

public enum PictureSource: Equatable, Sendable {
    case person
    case agent
}

/// A tile's picture is the whole desktop as last seen, by the person or by an agent: the newer of the two.
public enum PictureRules {
    /// A picture taken this recently on a machine that is online is Live.
    public static let liveMs: Int64 = 75_000

    public static func newest(person: Int64?, agent: Int64?) -> PictureSource? {
        let p = person ?? 0
        let a = agent ?? 0
        if p <= 0, a <= 0 { return nil }
        return p >= a ? .person : .agent
    }

    /// "Live", or how long ago the picture was taken; nothing without a picture.
    public static func tag(takenMs: Int64, now: Int64, online: Bool) -> String? {
        guard takenMs > 0 else { return nil }
        if online, now - takenMs < liveMs { return "Live" }
        let age = Fmt.age(takenMs, now: now)
        return age == "now" ? "Just now" : "\(age) ago"
    }

    /// The mochi poster a machine with no picture shows.
    public static func mochi(online: Bool, working: Int) -> String {
        if !online { return "offline" }
        return working > 0 ? "working" : "idle"
    }

    public static func latestThread(_ candidates: [PictureThread]) -> String? {
        candidates.max { $0.updatedMs < $1.updatedMs }?.id
    }

    /// A picture replaces the one kept only when it is newer.
    public static func accepts(stored: Int64?, incoming: Int64) -> Bool {
        incoming > 0 && incoming > (stored ?? 0)
    }

    /// The phone's copy goes the moment pictures are off, or when none was taken since they went on again. A computer
    /// that is away or cannot take one now keeps its last, and so does a row not read yet.
    public static func dropCopy(_ facts: SnapshotFacts?) -> Bool {
        guard let facts else { return false }
        return facts.state == "off" || facts.stillMs == 0
    }

    /// Machines the phone keeps a picture of that are no longer paired.
    public static func stale(stored: Set<String>, paired: Set<String>) -> Set<String> {
        stored.subtracting(paired)
    }
}

/// An HTTP date header ("Wed, 21 Oct 2015 07:28:00 GMT") as unix milliseconds.
public enum HTTPDate {
    public static func ms(_ header: String?) -> Int64? {
        guard let header else { return nil }
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.timeZone = TimeZone(identifier: "GMT")
        f.dateFormat = "EEE, dd MMM yyyy HH:mm:ss zzz"
        guard let d = f.date(from: header) else { return nil }
        return Int64((d.timeIntervalSince1970 * 1000).rounded())
    }
}
