import AppRules
import Testing

/// A machine's Hardware group as the "Machine hardware" prototype writes it: meters while online, plain values when
/// not, and no group for a daemon too old to say.
struct HardwareTests {
    private let gb: Int64 = 1 << 30
    private var studio: HardwareFacts {
        HardwareFacts(cpu: "M3 Max", cores: 16, gpu: "Apple M3 Max", memoryBytes: 64 * gb, diskBytes: 1024 * gb)
    }

    @Test func onlineShowsMeters() {
        let rows = Hardware.rows(studio, load: LoadFacts(cpu: 0.34, memory: 0.61, diskFreeBytes: 600 * gb))
        #expect(
            rows == [
                HardwareRow("Processor", "M3 Max \u{00B7} 16 cores"),
                HardwareRow("Graphics", "Apple M3 Max"),
                HardwareRow("Processor Load", "34%", meter: 34),
                HardwareRow("Memory", "61% of 64 GB", meter: 61),
                HardwareRow("Disk", "600 GB free of 1 TB", meter: (1 - 600.0 / 1024) * 100)
            ])
    }

    @Test func offlineShowsPlainValues() {
        let h = HardwareFacts(cpu: "Xeon", cores: 8, gpu: "", memoryBytes: 16 * gb, diskBytes: 100 * gb)
        #expect(
            Hardware.rows(h, load: nil) == [
                HardwareRow("Processor", "Xeon \u{00B7} 8 cores"), HardwareRow("Memory", "16 GB"), HardwareRow("Disk", "100 GB")
            ])
    }

    @Test func aReadingTheDaemonCouldNotTakeIsAPlainValue() {
        let rows = Hardware.rows(studio, load: LoadFacts(cpu: -1, memory: -1, diskFreeBytes: 0))
        #expect(rows.map(\.label) == ["Processor", "Graphics", "Memory", "Disk"])
        #expect(rows.allSatisfy { $0.meter == nil })
    }

    @Test func noGroupForADaemonTooOldToSay() {
        #expect(Hardware.rows(nil, load: nil).isEmpty)
        #expect(Hardware.rows(HardwareFacts(), load: LoadFacts(cpu: 0.5, memory: 0.5, diskFreeBytes: gb)).isEmpty)
    }

    @Test func processorWithoutItsCoresOrName() {
        #expect(Hardware.rows(HardwareFacts(cpu: "Xeon", memoryBytes: gb), load: nil).first == HardwareRow("Processor", "Xeon"))
        #expect(Hardware.rows(HardwareFacts(cores: 4, memoryBytes: gb), load: nil).first == HardwareRow("Processor", "4 cores"))
        #expect(Hardware.rows(HardwareFacts(memoryBytes: gb), load: nil).map(\.label) == ["Memory"])
    }

    @Test func metersStayInTheirBar() {
        let rows = Hardware.rows(studio, load: LoadFacts(cpu: 1.7, memory: 0, diskFreeBytes: 2048 * gb))
        #expect(rows.compactMap(\.meter) == [100, 0, 0])
        #expect(rows[2].value == "170%")
    }

    @Test func sizes() {
        #expect(Hardware.size(0) == "0 GB")
        #expect(Hardware.size(gb / 2) == "0.5 GB")
        #expect(Hardware.size(8 * gb) == "8 GB")
        #expect(Hardware.size(gb * 25 / 2) == "13 GB")
        #expect(Hardware.size(999 * gb) == "999 GB")
        #expect(Hardware.size(1024 * gb) == "1 TB")
        #expect(Hardware.size(1536 * gb) == "1.5 TB")
        #expect(Hardware.size(4 * 1024 * gb) == "4 TB")
    }
}
