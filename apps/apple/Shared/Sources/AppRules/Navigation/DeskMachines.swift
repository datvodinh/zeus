/// The pages of a phone's Machines tab in the three places the desk has for them, and back.
public struct DeskMachines: Equatable, Sendable {
    public var place: PhoneTab
    public var pages: [Route]

    public init(place: PhoneTab, pages: [Route]) { (self.place, self.pages) = (place, pages) }

    public init(phone stack: [Route]) {
        let at = stack.lastIndex { $0.place != nil } ?? 0
        let pages = Array(stack.dropFirst(at))
        self.init(place: pages.first?.place ?? .machines, pages: pages.filter { $0 != .agents && $0 != .credentials && $0 != .machines })
    }

    public var phone: [Route] {
        switch place {
        case .agents: [.agents] + pages
        case .keys: [.credentials] + pages
        default: pages
        }
    }
}
