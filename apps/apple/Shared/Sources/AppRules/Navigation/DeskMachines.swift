/// A phone's Machines tab in the three places the desk has for it, and back.
public struct DeskMachines: Equatable, Sendable {
    public var place: PhoneTab
    public var pages: [Route]

    public init(place: PhoneTab, pages: [Route]) { (self.place, self.pages) = (place, pages) }

    public init(phone stack: [Route], part: MachinesPart) {
        guard let at = stack.lastIndex(where: { $0.place != nil }), let place = stack[at].place else {
            self.init(place: part == .agents ? .agents : .machines, pages: stack)
            return
        }
        self.init(place: place, pages: stack.dropFirst(at).filter { $0 != .credentials })
    }

    public var part: MachinesPart { place == .machines ? .machines : .agents }
    public var phone: [Route] { place == .keys ? [.credentials] + pages : pages }
}
