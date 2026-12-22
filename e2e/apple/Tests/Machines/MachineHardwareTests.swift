import XCTest

/// A worker's page shows its Hardware after its sign-ins: Processor, Memory and Disk, meters while it is online and
/// plain values once it is off.
final class MachineHardwareTests: ShotCase {
    func testHardwareOnlineThenOffline() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        machineMenu("machine-details")
        see(el("machine-hardware"), 60)
        see(el("hardware-processor"))
        // The real daemon on the runner says its memory and disk, and how full they are.
        try await eventually("memory as a meter while online", 60) { self.el("hardware-memory").label.contains("% of") }
        XCTAssertTrue(el("hardware-disk").label.contains("free of"), el("hardware-disk").label)
        shot("MachineHardware")

        try await broker.turnOff("linux-02")
        try await eventually("plain values once offline", 90) {
            let memory = self.el("hardware-memory").label
            return !memory.contains("% of") && memory.contains("GB") && !self.el("hardware-disk").label.contains("free of")
        }
        XCTAssertFalse(el("hardware-processor-load").exists, "no load for a machine that is off")
        shot("MachineHardwareOffline")
    }
}
