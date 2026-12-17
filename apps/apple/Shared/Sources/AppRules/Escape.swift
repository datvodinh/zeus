/// What one press of Escape closes on the desk, the nearest first (mac-spec, The live screen): the search palette,
/// then an artifact filling the window, then the live frame of the thread on top of the pane, then the pane. With
/// none of them open it does nothing.
public enum EscapeStep: Equatable, Sendable {
    case palette
    case fill
    case frame
    case pane
    case nothing

    /// `filled` is the page filling the window, `frame` the thread whose live frame is open, `pane` whether the pane
    /// shows, `pages` what is over its Overview. A filled page or a frame counts only while its page is the one on top
    /// of a shown pane: anywhere else it is not on screen.
    public static func next(searching: Bool, filled: Route? = nil, frame: String?, pane: Bool, pages: [Route]) -> Self {
        if searching { return .palette }
        guard pane else { return .nothing }
        if let filled, pages.last == filled { return .fill }
        if let frame, pages.last == .thread(frame) { return .frame }
        return .pane
    }
}
