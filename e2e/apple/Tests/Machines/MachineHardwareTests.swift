import XCTest

/// A machine's page shows its load: Processor, Memory and Disk while it is online, plain sizes once it is off.
final class MachineHardwareTests: AppCase {
    func testLoadOnlineThenSizesOffline() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        see(el("machine-hardware"), 60)
        // The real daemon on the runner says its memory and disk, and how full they are.
        see(text("Processor"), 60)
        let used = app.staticTexts.matching(NSPredicate(format: "label MATCHES %@", #"\d+ of [\d.]+ [GT]B"#)).firstMatch
        let free = app.staticTexts.matching(NSPredicate(format: "label MATCHES %@", #"[\d.]+ [GT]B free"#)).firstMatch
        see(used, 60)
        see(free)

        try await broker.turnOff("linux-02")
        gone(used, 90)
        gone(free)
        see(text("Memory"))
        XCTAssertFalse(app.staticTexts["Processor"].exists, "no load for a machine that is off")
        see(el("machine-line"))
    }
}
