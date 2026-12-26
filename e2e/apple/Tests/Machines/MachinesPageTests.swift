import XCTest

/// The Machines page on iPhone: every machine one tile, two across, with its name and one line; a tap opens the
/// machine's page, and what is rarely needed sits in its ••• menu.
final class MachinesPageTests: AppCase {
    private func snapshots(_ name: String) async throws -> JSON {
        let m = try await broker.machines().first { $0["name"] as? String == name }
        return (m?["screen"] as? JSON)?["snapshots"] as? JSON ?? [:]
    }

    func testMachinesGoTwoAcrossInNameOrder() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("studio")
        try await broker.machine("air")
        try await launch()
        openMachines()
        try await eventually("two tiles that are free") {
            let tiles = self.all("machine-card")
            return tiles.count == 2 && tiles.allElementsBoundByIndex.allSatisfy { $0.label.contains("Free") }
        }
        let tiles = all("machine-card").allElementsBoundByIndex.sorted { $0.frame.minX < $1.frame.minX }
        XCTAssertTrue(tiles[0].label.contains("air"), "by name, not by state: \(tiles[0].label)")
        XCTAssertTrue(tiles[1].label.contains("studio"), tiles[1].label)
        XCTAssertEqual(tiles[0].frame.minY, tiles[1].frame.minY, accuracy: 2, "two across")
        XCTAssertLessThan(tiles[0].frame.width, app.frame.width * 0.6)
    }

    func testTheMachinePageItsAgentsAndItsMenu() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        see(el("machine-detail"))
        see(el("machine-hardware"), 60)
        tap("machine-agents")
        see(text("Claude Code"))
        leave()
        see(el("machine-detail"))
        machineMenu("machine-details")
        see(el("machine-about"))
        see(el("machine-system"))
        leave()
        machineMenu("open-credentials")
        see(el("add-connection"))
    }

    /// The offer to picture the machine's own screen. What this stack's daemon says about its screen decides which
    /// shows; the test follows it: the menu's item when it offers, the reason when it cannot.
    func testTurnOnAndOffThePicturesOfTheMachinesOwnScreen() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        see(el("machine-detail"))
        let why = el("screen-why")
        if why.waitForExistence(timeout: 20) {
            XCTAssertFalse(why.label.isEmpty, "it says why plainly")
            tap("machine-more")
            see(el("machine-details"))
            XCTAssertFalse(el("machine-pictures").exists)
            return
        }
        try await deviceKey()
        machineMenu("machine-pictures")
        see(text("Only the newest picture is kept, and only on your iPhone."))
        tap("screen-turn-on")
        try await eventually("pictures are on") { try await self.snapshots("linux-02")["state"] as? String == "on" }
        gone(el("screen-ask"))
        machineMenu("machine-pictures")
        try await eventually("pictures are off again") { try await self.snapshots("linux-02")["state"] as? String == "off" }
    }
}
