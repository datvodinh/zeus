public struct TypedKeys: Equatable, Sendable {
    private static let start = "\u{200B}"
    private static let most = 64

    public private(set) var text = Self.start

    public init() {}

    public mutating func change(to now: String) -> [ScreenInputEvent] {
        guard now != text else { return [] }
        let was = text.dropFirst()
        let begins = now.hasPrefix(Self.start)
        let next = begins ? now.dropFirst() : now[...]
        let events = Self.events(was, next)
        text = next.count > Self.most ? Self.start : Self.start + next
        return events.isEmpty && !begins ? [ScreenInputEvent(action: "key", text: "backspace")] : events
    }

    public mutating func enter() -> ScreenInputEvent {
        text = Self.start
        return ScreenInputEvent(action: "key", text: "enter")
    }

    private static func events(_ was: Substring, _ next: Substring) -> [ScreenInputEvent] {
        let same = zip(was, next).prefix { $0 == $1 }.count
        let gone = Array(repeating: ScreenInputEvent(action: "key", text: "backspace"), count: was.count - same)
        let come = String(next.dropFirst(same))
        return come.isEmpty ? gone : gone + [ScreenInputEvent(action: "type", text: come)]
    }
}
