import CoreFFI
import Foundation
import Wire

/// A thread's steps list (contract 15): the pages `thread.steps` answered, with the live steps of its stream.
extension Client {
    public func steps(_ thread: String) -> StepsView {
        track(Streams.thread(thread))
        if let v = views.steps[thread] { return v }
        let v = core.steps(thread: thread)
        views.steps[thread] = v
        return v
    }

    /// Pages the next `thread.steps` of a thread into the core; the thread's stream then counts as changed.
    public func pageSteps(_ thread: String) async throws {
        var q = Protocol_V1_ThreadSteps()
        q.thread = thread
        q.after = core.steps(thread: thread).after
        q.limit = stepsPage()
        let page = try await call(.threadSteps(q)) { r -> Protocol_V1_Steps? in
            if case .steps(let s) = r { return s }
            return nil
        }
        try core.addSteps(thread: thread, json: page.jsonString())
        markDirty(Streams.thread(thread))
    }

    /// Where a computer step's picture is served (`GET /v1/threads/{thread}/steps/{index}`), for a signed-in fetch.
    public func stepPicture(_ thread: String, index: Int32) -> URL {
        base.appending(path: "v1/threads/\(thread)/steps/\(index)")
    }
}
