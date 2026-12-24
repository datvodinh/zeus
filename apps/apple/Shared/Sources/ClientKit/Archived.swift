import CoreFFI
import Foundation

/// Archived projects and deleting one (contract 18): the Archived list reads `project.list` with archived, and a
/// project deleted here or elsewhere (`project.removed`, folded by the core) leaves every list with a toast.
extension AppModel {
    /// Reads the archived projects, newest first.
    public func loadArchived() async {
        guard let client else { return }
        var req = Protocol_V1_ProjectList()
        req.archived = true
        guard let p = try? await client.call(.projectList(req), { if case .projects(let x) = $0 { x } else { nil } }) else { return }
        archived = p.projects.sorted { Self.latest($0) > Self.latest($1) }
    }

    /// When a row was last busy: its last message, else when it was made.
    static func latest(_ p: Project) -> Int64 {
        p.lastMessage.atMs > 0 ? p.lastMessage.atMs : p.createdMs
    }

    /// Takes the projects the core says were deleted. One this app listed leaves its lists and says so; one it never
    /// listed (an old deletion the stream replays) changes nothing.
    func noteRemoved() {
        guard let client else { return }
        for id in client.core.removedProjects() where !removedSeen.contains(id) {
            removedSeen.insert(id)
            guard let p = project(id) ?? archived.first(where: { $0.id == id }) else { continue }
            projects.removeAll { $0.id == id }
            archived.removeAll { $0.id == id }
            deleted = p
            show("\(p.name) was deleted")
        }
    }

    /// Brings an archived project back to Projects.
    @discardableResult
    public func unarchive(_ id: String) async -> Bool {
        guard await setFlags(id, archived: false) else { return false }
        archived.removeAll { $0.id == id }
        await loadArchived()
        return true
    }
}
