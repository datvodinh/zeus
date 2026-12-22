import ClientKit
import CoreFFI

/// A message the coordinator sent a thread, or a thread sent the coordinator: the line it makes in the chat or the
/// plain words it makes in the thread.
struct RelayNote: Identifiable {
    let id: String
    let ts: Int64
    /// The thread on the other end; empty when it is the coordinator.
    let thread: String
    let title: String
    let text: String

    init?(_ row: FeedRow) {
        guard case .item(.relay(let id, let ts, let thread, let title, let text)) = row else { return nil }
        self.id = id
        self.ts = ts
        self.thread = thread
        self.title = title
        self.text = text
    }

    var who: String { thread.isEmpty ? "the coordinator" : title.isEmpty ? "Thread" : title }
}
