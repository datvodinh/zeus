/// The files of a change as a page reads them. It may ask again before the last question is answered, so each question has
/// a number, and the page always knows what stands there: the files, a wait for them, or why there are none.
public struct ChangeRead<File> {
    public enum Stand: Equatable, Sendable {
        case waits, has
        case failed(String)
    }

    public private(set) var files: [File] = []
    private var asked = 0
    private var here = 0
    private var open: Set<Int> = []
    private var why = ""

    public init() {}

    public var stand: Stand { here > 0 ? .has : open.isEmpty && asked > 0 ? .failed(why) : .waits }

    /// The number of the question that goes out now.
    public mutating func asks() -> Int {
        asked += 1
        open.insert(asked)
        return asked
    }

    /// Whether these files count: not when a newer question has its files already.
    @discardableResult
    public mutating func takes(_ files: [File], for question: Int) -> Bool {
        open.remove(question)
        guard question > here else { return false }
        (here, self.files) = (question, files)
        return true
    }

    public mutating func fails(_ why: String, for question: Int) {
        open.remove(question)
        self.why = why
    }
}
