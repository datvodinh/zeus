/// How often a page is drawn on its way. AppKit lets one that gets slow skip every second frame long before it rests, and
/// the eye sees that as a stutter.
public enum PageRate {
    /// The frames a second to ask for when `asked` are: all that the screen has while a page moves. 0 is no wish.
    public static func frames(asked: Float, moves: Bool, screen: Float) -> Float {
        moves && asked > 0 ? max(asked, screen) : asked
    }
}
