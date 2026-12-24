public struct HostOrder<Host> {
    private let harness: (Host) -> String
    private let new: (String) -> Host

    public init(harness: @escaping (Host) -> String, new: @escaping (String) -> Host) {
        self.harness = harness
        self.new = new
    }

    public func turn(_ hosts: [Host], _ agent: String, on: Bool) -> [Host] {
        let mine = hosts.filter { harness($0) == agent }
        let rest = hosts.filter { harness($0) != agent }
        return on ? (mine.isEmpty ? [new(agent)] : mine) + rest : rest
    }

    public static func moved(_ hosts: [Host], from: Int, to: Int) -> [Host] {
        guard hosts.indices.contains(from), hosts.indices.contains(to) else { return hosts }
        var next = hosts
        next.insert(next.remove(at: from), at: to)
        return next
    }
}
