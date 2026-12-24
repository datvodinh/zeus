import AppRules
import Testing

struct HardwareTests {
    private let gb: Int64 = 1 << 30
    private var studio: HardwareFacts { HardwareFacts(memoryBytes: 64 * gb, diskBytes: 2048 * gb) }

    @Test func aMachineThatIsOnlineSaysWhatIsInUse() {
        let rows = Hardware.loads(studio, load: LoadFacts(cpu: 0.124, memory: 0.64, diskFreeBytes: 1229 * gb))
        #expect(rows == [HardwareRow("Processor", "12%"), HardwareRow("Memory", "41 of 64 GB"), HardwareRow("Disk", "1.2 TB free")])
    }

    @Test func withoutALoadOnlyTheSizesStand() {
        #expect(Hardware.loads(studio, load: nil) == [HardwareRow("Memory", "64 GB"), HardwareRow("Disk", "2 TB")])
        let unknown = LoadFacts(cpu: -1, memory: -1, diskFreeBytes: 0)
        #expect(Hardware.loads(studio, load: unknown) == [HardwareRow("Memory", "64 GB"), HardwareRow("Disk", "2 TB")])
    }

    @Test func aDaemonTooOldToSayHasNoRows() {
        #expect(Hardware.loads(nil, load: nil).isEmpty)
        #expect(Hardware.loads(HardwareFacts(memoryBytes: 0, diskBytes: 0), load: nil).isEmpty)
    }

    @Test func sizes() {
        #expect(Hardware.size(0) == "0 GB")
        #expect(Hardware.size(gb / 2) == "0.5 GB")
        #expect(Hardware.size(8 * gb) == "8 GB")
        #expect(Hardware.size(gb * 25 / 2) == "13 GB")
        #expect(Hardware.size(999 * gb) == "999 GB")
        #expect(Hardware.size(1024 * gb) == "1 TB")
        #expect(Hardware.size(1536 * gb) == "1.5 TB")
    }
}
