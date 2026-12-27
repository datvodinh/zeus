/// How a page follows its room while that gets wider or narrower, many times a second.
public enum PageMoves {
    /// A page that has nothing beside its middle keeps its width and only moves. It is laid out once, when that is over. Any
    /// other page is laid out at each step. No more of a page's width than `widest` has anything on it.
    public static func only(page: Double, room: Double, widest: Double) -> Bool { page > 0 && page != room && min(page, room) >= widest }
}
