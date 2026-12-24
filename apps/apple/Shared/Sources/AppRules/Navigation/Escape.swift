public enum EscapeStep: Equatable, Sendable {
    case palette
    case pane
    case nothing

    public static func next(searching: Bool, pane: Bool) -> Self {
        searching ? .palette : pane ? .pane : .nothing
    }
}
