import Foundation

public struct HardwareFacts: Equatable, Sendable {
    public let memoryBytes: Int64
    public let diskBytes: Int64

    public init(memoryBytes: Int64, diskBytes: Int64) {
        self.memoryBytes = memoryBytes
        self.diskBytes = diskBytes
    }
}

public struct LoadFacts: Equatable, Sendable {
    public let cpu: Double
    public let memory: Double
    public let diskFreeBytes: Int64

    public init(cpu: Double, memory: Double, diskFreeBytes: Int64) {
        self.cpu = cpu
        self.memory = memory
        self.diskFreeBytes = diskFreeBytes
    }
}

public struct HardwareRow: Equatable, Sendable {
    public let label: String
    public let value: String

    public init(_ label: String, _ value: String) {
        self.label = label
        self.value = value
    }
}

public enum Hardware {
    private static let gb = Double(1 << 30)

    public static func loads(_ h: HardwareFacts?, load: LoadFacts?) -> [HardwareRow] {
        guard let h else { return [] }
        var rows: [HardwareRow] = []
        if let load, load.cpu >= 0 { rows.append(HardwareRow("Processor", "\(Int((load.cpu * 100).rounded()))%")) }
        if h.memoryBytes > 0 { rows.append(HardwareRow("Memory", memory(h.memoryBytes, load))) }
        if h.diskBytes > 0 { rows.append(HardwareRow("Disk", disk(h.diskBytes, load))) }
        return rows
    }

    public static func size(_ bytes: Int64) -> String {
        let size = Double(bytes) / gb
        if size >= 1000 { return "\(tenths(size / 1024)) TB" }
        return size >= 10 ? "\(Int(size.rounded())) GB" : "\(tenths(size)) GB"
    }

    private static func memory(_ all: Int64, _ load: LoadFacts?) -> String {
        guard let load, load.memory >= 0 else { return size(all) }
        return "\(Int((load.memory * Double(all) / gb).rounded())) of \(size(all))"
    }

    private static func disk(_ all: Int64, _ load: LoadFacts?) -> String {
        guard let load, load.diskFreeBytes > 0 else { return size(all) }
        return "\(size(load.diskFreeBytes)) free"
    }

    private static func tenths(_ x: Double) -> String {
        let r = (x * 10).rounded() / 10
        return r == r.rounded() ? "\(Int(r))" : String(format: "%.1f", r)
    }
}
