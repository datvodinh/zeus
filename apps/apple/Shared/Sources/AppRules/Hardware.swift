import Foundation

/// What a worker says of its hardware at each connect (`MachineHardware`).
public struct HardwareFacts: Equatable, Sendable {
    public var cpu = ""
    public var cores = 0
    public var gpu = ""
    public var memoryBytes: Int64 = 0
    public var diskBytes: Int64 = 0

    public init(cpu: String = "", cores: Int = 0, gpu: String = "", memoryBytes: Int64 = 0, diskBytes: Int64 = 0) {
        self.cpu = cpu
        self.cores = cores
        self.gpu = gpu
        self.memoryBytes = memoryBytes
        self.diskBytes = diskBytes
    }
}

/// How busy a worker is now (`MachineLoad`): shares of 0 to 1, below 0 when the daemon could not tell.
public struct LoadFacts: Equatable, Sendable {
    public var cpu: Double
    public var memory: Double
    public var diskFreeBytes: Int64

    public init(cpu: Double, memory: Double, diskFreeBytes: Int64) {
        self.cpu = cpu
        self.memory = memory
        self.diskFreeBytes = diskFreeBytes
    }
}

/// One row of the Hardware group: a meter (0 to 100) or a plain value.
public struct HardwareRow: Equatable, Sendable {
    public let label: String
    public let value: String
    public let meter: Double?

    public init(_ label: String, _ value: String, meter: Double? = nil) {
        self.label = label
        self.value = value
        self.meter = meter
    }
}

/// A machine's Hardware group, as the web's: the processor and graphics, then the load, memory and disk as meters while
/// the machine is online and as plain values when it is not.
public enum Hardware {
    /// The rows; none for a daemon too old to say. `load` is nil while the machine is offline.
    public static func rows(_ h: HardwareFacts?, load: LoadFacts?) -> [HardwareRow] {
        guard let h, !h.cpu.isEmpty || h.memoryBytes > 0 || h.diskBytes > 0 else { return [] }
        var out: [HardwareRow] = []
        let processor = [h.cpu, h.cores > 0 ? "\(h.cores) cores" : ""].filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
        if !processor.isEmpty { out.append(HardwareRow("Processor", processor)) }
        if !h.gpu.isEmpty { out.append(HardwareRow("Graphics", h.gpu)) }
        if let l = load, l.cpu >= 0 { out.append(HardwareRow("Processor Load", pct(l.cpu), meter: bar(l.cpu))) }
        if h.memoryBytes > 0 {
            if let l = load, l.memory >= 0 {
                out.append(HardwareRow("Memory", "\(pct(l.memory)) of \(size(h.memoryBytes))", meter: bar(l.memory)))
            } else {
                out.append(HardwareRow("Memory", size(h.memoryBytes)))
            }
        }
        if h.diskBytes > 0 {
            if let l = load, l.diskFreeBytes > 0 {
                let used = 1 - Double(l.diskFreeBytes) / Double(h.diskBytes)
                out.append(HardwareRow("Disk", "\(size(l.diskFreeBytes)) free of \(size(h.diskBytes))", meter: bar(used)))
            } else {
                out.append(HardwareRow("Disk", size(h.diskBytes)))
            }
        }
        return out
    }

    /// Bytes as a short size in binary units: 34359738368 is "32 GB", 1.5 TiB "1.5 TB".
    public static func size(_ bytes: Int64) -> String {
        let gb = Double(bytes) / Double(1 << 30)
        if gb >= 1000 { return "\(tenths(gb / 1024)) TB" }
        return gb >= 10 ? "\(Int(gb.rounded())) GB" : "\(tenths(gb)) GB"
    }

    private static func tenths(_ x: Double) -> String {
        let r = (x * 10).rounded() / 10
        return r == r.rounded() ? "\(Int(r))" : String(format: "%.1f", r)
    }

    private static func pct(_ share: Double) -> String { "\(Int((share * 100).rounded()))%" }

    private static func bar(_ share: Double) -> Double { min(100, max(0, share * 100)) }
}
