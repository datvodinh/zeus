import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// The view models the core builds for each screen.
extension Client {
    public func chat(_ project: String) -> ChatView {
        track(Streams.chat(project))
        return core.chat(project: project)
    }

    public func thread(_ id: String) -> ThreadView {
        track(Streams.thread(id))
        return core.thread(id: id)
    }

    public func threads(_ project: String) -> [ThreadVm] {
        track(Streams.chat(project))
        return core.threads(project: project)
    }

    public func inbox() -> InboxView {
        track(Streams.inbox)
        return core.inbox()
    }

    public func fleet() -> FleetView {
        track(Streams.fleet)
        return core.fleet()
    }
}
