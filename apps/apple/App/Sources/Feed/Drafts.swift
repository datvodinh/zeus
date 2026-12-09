import Observation

/// What you were writing in each chat and thread, kept while you go elsewhere, as in Messages. In memory only, so
/// signing out or quitting leaves nothing behind.
@MainActor
@Observable
final class Drafts {
    static let shared = Drafts()
    private var texts: [String: String] = [:]

    subscript(stream: String) -> String {
        get { texts[stream] ?? "" }
        set { texts[stream] = newValue.isEmpty ? nil : newValue }
    }
}
