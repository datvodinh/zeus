import Foundation

/// Something dropped on a chat: its size and whether it is a folder.
public struct DroppedItem: Equatable, Sendable {
    public let size: Int64
    public let folder: Bool

    public init(size: Int64, folder: Bool) {
        self.size = size
        self.folder = folder
    }
}

/// Files dropped on a chat join its composer as attachments, as the plus's Files does. Only a chat takes a drop: a
/// thread's message carries no files (`thread.send` has no attachments).
public enum FileDrop {
    public enum Verdict: Equatable, Sendable {
        case attach
        case tooBig
        case folder
    }

    public static func verdict(_ item: DroppedItem, limit: Int64) -> Verdict {
        if item.folder { return .folder }
        return item.size > limit ? .tooBig : .attach
    }

    /// The one toast after a drop that left something out: the size first, as the plus's Files says it.
    public static func refusal(_ verdicts: [Verdict], tooBig: String) -> String? {
        if verdicts.contains(.tooBig) { return tooBig }
        return verdicts.contains(.folder) ? "Folders can\u{2019}t be attached" : nil
    }
}
