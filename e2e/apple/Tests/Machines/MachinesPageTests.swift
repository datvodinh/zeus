import XCTest

/// The Machines page on iPhone: every machine one tile, its name and one word; a tap opens the machine page with its
/// status line and load, and everything else sits in its ••• menu.
final class MachinesPageTests: AppCase {
    private func snapshots(_ name: String) async throws -> JSON {
        let m = try await broker.machines().first { $0["name"] as? String == name }
        return (m?["screen"] as? JSON)?["snapshots"] as? JSON ?? [:]
    }

    func testOneMachineFillsTheWidthWithItsNameAndOneWord() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        let card = el("machine-card")
        see(card)
        try await eventually("the one word is Ready") { card.label.contains("Ready") }
        XCTAssertTrue(card.label.contains("linux-02"), card.label)
        XCTAssertGreaterThan(card.frame.width, app.frame.width * 0.85, "a single machine fills the width")
        XCTAssertFalse(el("add-machine-card").exists, "no Add tile")
        XCTAssertFalse(el("machine-hero").exists)
        XCTAssertFalse(el("coordinator-usage").exists, "the usage ring is on Agents")
        see(el("machines-plus"))
    }

    func testTwoMachinesGoTwoAcrossInNameOrder() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("studio")
        try await broker.machine("air")
        try await launch()
        openMachines()
        try await eventually("two tiles") { self.all("machine-card").count == 2 }
        let cards = all("machine-card").allElementsBoundByIndex.sorted { $0.frame.minX < $1.frame.minX }
        XCTAssertTrue(cards[0].label.contains("air"), "by name, not by state: \(cards[0].label)")
        XCTAssertTrue(cards[1].label.contains("studio"), cards[1].label)
        XCTAssertEqual(cards[0].frame.minY, cards[1].frame.minY, accuracy: 2, "two across")
        XCTAssertLessThan(cards[0].frame.width, app.frame.width * 0.6)
    }

    func testTheMachinePageShowsItsStatusLoadAndMenu() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        try await eventually("the status line says Ready") { self.el("machine-state-line").label == "Ready" }
        see(el("machine-cpu"), 60)
        see(el("machine-memory"))
        see(el("machine-free"))

        tap("machine-menu")
        see(el("machine-details"))
        see(el("open-credentials"))
        tap("open-credentials")
        see(el("add-credential"))
        app.navigationBars.buttons.firstMatch.tap()
        machineMenu("machine-details")
        see(el("machine-hardware"), 60)
    }

    func testTheConnectionsPageIsInThePlusMenu() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await launch()
        openMachines("credentials")
        see(el("add-credential"))
    }

    /// The offer to picture the computer's own screen. What this stack's daemon says about its screen decides which
    /// card shows; the test follows it: Turn On when it offers, the reason when it cannot.
    func testTurnOnAndOffThePicturesOfTheComputersOwnScreen() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        try await broker.machine("linux-02")
        try await launch()
        openMachines()
        tap("machine-card")
        see(el("machine-state-line"))
        let ask = el("screen-ask")
        let why = el("screen-why")
        _ = ask.waitForExistence(timeout: 20) || why.waitForExistence(timeout: 1)
        if why.exists {
            XCTAssertFalse(why.label.isEmpty, "it says why plainly")
            XCTAssertFalse(el("screen-turn-on").exists)
            return
        }
        try XCTSkipUnless(ask.exists, "this daemon does not report pictures of its screen")
        see(text("Only the newest picture is kept, and only on your iPhone."))
        try await broker.stepUp()
        tap("screen-turn-on")
        try await eventually("pictures are on") { try await self.snapshots("linux-02")["state"] as? String == "on" }
        gone(ask, 30)

        machineMenu("screen-turn-off")
        try await eventually("pictures are off again") { try await self.snapshots("linux-02")["state"] as? String == "off" }
        see(ask, 30)
    }
}
