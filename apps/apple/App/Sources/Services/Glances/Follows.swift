import Foundation
import Observation

@MainActor
@Observable
final class Follows {
    static let shared = Follows()
    private(set) var ids: Set<String>

    private init() { ids = Set(UserDefaults.standard.stringArray(forKey: "followed") ?? []) }

    func toggle(_ id: String) {
        if ids.contains(id) { ids.remove(id) } else { ids.insert(id) }
        UserDefaults.standard.set(Array(ids), forKey: "followed")
        GlanceWriter.shared.kick()
    }
}
