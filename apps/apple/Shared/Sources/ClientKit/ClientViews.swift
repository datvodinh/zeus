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
        if let v = views.chats[project] { return v }
        let v = core.chat(project: project)
        views.chats[project] = v
        return v
    }

    public func thread(_ id: String) -> ThreadView {
        track(Streams.thread(id))
        if let v = views.threads[id] { return v }
        let v = core.thread(id: id)
        views.threads[id] = v
        return v
    }

    public func threads(_ project: String) -> [ThreadVm] {
        track(Streams.chat(project))
        if let v = views.lists[project] { return v }
        let v = core.threads(project: project)
        views.lists[project] = v
        return v
    }

    /// The project's pull requests the core knows, for the chips that name them.
    public func pulls(_ project: String) -> [PullVm] {
        track(Streams.chat(project))
        if let v = views.pulls[project] { return v }
        let v = core.pulls(project: project)
        views.pulls[project] = v
        return v
    }

    /// An artifact's comments and the pins on its parts. `present` names the parts the version on screen has: a
    /// comment on a part it lacks pins to the whole artifact.
    public func artifactComments(_ project: String, _ name: String, present: [String]) -> ArtifactCommentsVm {
        track(Streams.chat(project))
        return core.artifactComments(project: project, name: name, present: present)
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

/// The views the core last built, kept until the next event. Building one folds a whole stream and copies it out of
/// the core, and a feed asks again for every row it draws, so a scroll with nothing new must not pay for that.
/// Every event clears all of it: an event on one stream can change a thread that other streams' views show.
final class ViewCache {
    var chats: [String: ChatView] = [:]
    var threads: [String: ThreadView] = [:]
    var lists: [String: [ThreadVm]] = [:]
    var pulls: [String: [PullVm]] = [:]
    var steps: [String: StepsView] = [:]

    func clear() {
        chats.removeAll(keepingCapacity: true)
        threads.removeAll(keepingCapacity: true)
        lists.removeAll(keepingCapacity: true)
        pulls.removeAll(keepingCapacity: true)
        steps.removeAll(keepingCapacity: true)
    }
}
