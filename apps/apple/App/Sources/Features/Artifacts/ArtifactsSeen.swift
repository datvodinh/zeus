import CoreFFI
import Foundation
import Observation

/// The version of each artifact you last opened on this device: one that changed since carries a dot.
@MainActor
@Observable
final class ArtifactsSeen {
    static let shared = ArtifactsSeen()
    private static let key = "artifactsSeen"
    private var seen: [String: Int]

    private init() {
        seen = UserDefaults.standard.dictionary(forKey: Self.key) as? [String: Int] ?? [:]
    }

    func unseen(_ a: ArtifactVm) -> Bool { (seen[Self.id(a.project, a.name)] ?? 0) < Int(a.version) }

    func mark(_ project: String, _ name: String, _ version: Int32) {
        let k = Self.id(project, name)
        guard (seen[k] ?? 0) < Int(version) else { return }
        seen[k] = Int(version)
        UserDefaults.standard.set(seen, forKey: Self.key)
    }

    private static func id(_ project: String, _ name: String) -> String { "\(project)/\(name)" }
}
