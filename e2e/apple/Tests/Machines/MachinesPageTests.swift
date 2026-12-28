import XCTest

/// The Machines page on iPhone: every machine one tile, two across, with its name and one line; a tap opens the
/// machine's page, which has everything about it, and a held tile turns the picture of its screen on and off.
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
        try await eventually("two tiles with nothing running") {
            let tiles = self.all("machine-card")
            return tiles.count == 2 && tiles.allElementsBoundByIndex.allSatisfy { $0.label.contains("Nothing running") }
        }
        let tiles = all("machine-card").allElementsBoundByIndex.sorted { $0.frame.minX < $1.frame.minX }
        XCTAssertTrue(tiles[0].label.contains("air"), "by name, not by state: \(tiles[0].label)")
        XCTAssertTrue(tiles[1].label.contains("studio"), tiles[1].label)
        XCTAssertEqual(tiles[0].frame.minY, tiles[1].frame.minY, accuracy: 2, "two across")
        XCTAssertLessThan(tiles[0].frame.width, app.frame.width * 0.6)
    }

    func testAMachineIsOnePage() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        see(el("machine-detail"))
        see(el("signin-claude-code"), 60)
        let name = el("machine-name")
        reach(name)
        XCTAssertEqual(name.value as? String, "linux-02")
        reach(el("machine-description"))
        reach(el("remove"))
        XCTAssertFalse(el("checkout-add").exists, "code folders are the desk's")
    }

    /// The offer to picture the machine's own screen. What this stack's daemon says about its screen decides which
    /// shows; the test follows it: the held tile's item when it offers, the page's reason when no screen opens either.
    func testTurnOnAndOffThePicturesOfTheMachinesOwnScreen() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        try await deviceKey()
        let tile = el("machine-card")
        see(tile)
        tile.press(forDuration: 1)
        see(el("hold-open-machine"))
        guard el("machine-pictures").waitForExistence(timeout: 20) else {
            tap("hold-open-machine")
            see(el("machine-detail"))
            if el("machine-screen").exists { return }
            see(el("screen-why"))
            XCTAssertFalse(el("screen-why").label.isEmpty, "it says why plainly")
            return
        }
        tap("machine-pictures")
        see(text("Only the newest picture is kept, and only on your iPhone."))
        tap("screen-turn-on")
        try await eventually("pictures are on") { try await self.snapshots("linux-02")["state"] as? String == "on" }
        gone(el("screen-ask"))
        tile.press(forDuration: 1)
        tap("machine-pictures")
        try await eventually("pictures are off again") { try await self.snapshots("linux-02")["state"] as? String == "off" }
    }
}
