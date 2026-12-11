/// A message found by search: its project's chat opens and shows it in the middle, with the found-message fill.
public struct FoundMessage: Equatable, Sendable {
    public let project: String
    public let message: String

    public init(project: String, message: String) {
        self.project = project
        self.message = message
    }

    public enum Step: Equatable, Sendable {
        /// Not yet: the chat is still loading, or it is another project's chat.
        case wait
        /// Scroll to this feed row and mark it.
        case show(String)
        /// The message is no longer in its chat (deleted meanwhile): the chat stays at its end.
        case drop
    }

    /// What a chat does with it, from that chat's project, whether it has loaded, and its items' ids.
    public func step(chat: String, loaded: Bool, ids: [String]) -> Step {
        guard chat == project, loaded else { return .wait }
        return ids.contains(message) ? .show(message) : .drop
    }

    /// Opening a chat keeps the found message only when it is that chat's, so it never shows up in a later visit.
    public func kept(opening project: String) -> Bool { project == self.project }
}
