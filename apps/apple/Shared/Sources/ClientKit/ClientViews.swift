import AppRules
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
        if case .chat(let v) = view(.chat(project)) { v } else { core.chat(project: project) }
    }

    public func thread(_ id: String) -> ThreadView {
        if case .thread(let v) = view(.thread(id)) { v } else { core.thread(id: id) }
    }

    public func threads(_ project: String) -> [ThreadVm] {
        if case .threads(let v) = view(.threads(project)) { v } else { core.threads(project: project) }
    }

    /// The project's pull requests the core knows, for the chips that name them.
    public func pulls(_ project: String) -> [PullVm] {
        if case .pulls(let v) = view(.pulls(project)) { v } else { core.pulls(project: project) }
    }

    /// A thread's steps list (contract 15): the pages `thread.steps` answered, with the live steps of its stream.
    public func steps(_ thread: String) -> StepsView {
        if case .steps(let v) = view(.steps(thread)) { v } else { core.steps(thread: thread) }
    }

    private func view(_ key: ViewKey) -> BuiltView {
        track(key.stream)
        return views.value(key) { $0.build(core) }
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

/// A view that folds a whole stream and is copied out of the core. In a long chat that takes longer than a frame.
enum ViewKey: Hashable, Sendable {
    case chat(String), threads(String), pulls(String), thread(String), steps(String)

    var stream: String {
        switch self {
        case .chat(let project), .threads(let project), .pulls(let project): Streams.chat(project)
        case .thread(let id), .steps(let id): Streams.thread(id)
        }
    }

    /// Whether what was built is old once these streams have changed. A thread's record and its pull requests come on its
    /// project's chat too, also when nobody watches the thread.
    func isOld(_ built: BuiltView, after changed: Set<String>) -> Bool {
        if changed.contains(stream) { return true }
        guard case .thread(let view) = built else { return false }
        return view.thread.map { changed.contains(Streams.chat($0.project)) } ?? true
    }

    func build(_ core: Core) -> BuiltView {
        switch self {
        case .chat(let project): .chat(core.chat(project: project))
        case .threads(let project): .threads(core.threads(project: project))
        case .pulls(let project): .pulls(core.pulls(project: project))
        case .thread(let id): .thread(core.thread(id: id))
        case .steps(let id): .steps(core.steps(thread: id))
        }
    }
}

enum BuiltView: Sendable {
    case chat(ChatView), threads([ThreadVm]), pulls([PullVm]), thread(ThreadView), steps(StepsView)
}
