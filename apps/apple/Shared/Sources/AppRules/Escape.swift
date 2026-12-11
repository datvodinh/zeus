/// What one press of Escape closes on the desk, the nearest first (mac-spec, The live screen): the search palette,
/// then the live frame of the thread on top of the pane, then the pane. With none of them open it does nothing.
public enum EscapeStep: Equatable, Sendable {
    case palette
    case frame
    case pane
    case nothing

    /// `frame` is the thread whose live frame is open, `pane` whether the pane shows, `pages` what is over its
    /// Overview. A frame counts only while its thread is the page on top: anywhere else it is not on screen.
    public static func next(searching: Bool, frame: String?, pane: Bool, pages: [Route]) -> EscapeStep {
        if searching { return .palette }
        guard pane else { return .nothing }
        if let frame, pages.last == .thread(frame) { return .frame }
        return .pane
    }
}
