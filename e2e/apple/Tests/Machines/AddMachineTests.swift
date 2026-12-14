import XCTest

/// Add a Machine follows the pairing the broker reports on its code (guided-onboarding P3), on iPhone and the Mac:
/// the computer asks, you approve, it is ready; a denial says so and New Command gives a new code.
final class AddMachineTests: ShotCase {
    private func openSheet() async throws {
        try await broker.onboarded()
        try await launch()
        openMachines()
        tap("add-machine")
        see(el("command"))
        try await eventually("the command is there") { self.el("command").label.contains("install.sh") }
        see(el("pair-time"))
        XCTAssertTrue(el("pair-time").label.contains("It only connects to this broker."), el("pair-time").label)
    }

    func testTheCardShowsEachStageUntilTheComputerIsReady() async throws {
        try await openSheet()
        try await broker.pair(el("command").label, name: "linux-04")
        see(el("approve-machine"), 90)
        see(el("machine-fingerprint"))
        XCTAssertEqual(el("approve-add").label, "Approve with Passkey")
        // The owner's passkey is on the stack's side: confirm there, as Face ID would.
        try await broker.stepUp()
        tap("approve-add")
        see(el("pair-online"), 90)
        see(el("pair-ready"))
        see(el("pair-fingerprint"))
        tap("pair-done")
        gone(el("add-machine-sheet"))
    }

    func testADenialSaysSoAndNewCommandGivesANewCode() async throws {
        try await openSheet()
        let before = el("command").label
        try await broker.pair(before, name: "linux-05")
        see(el("approve-machine"), 90)
        tap("reject")
        see(el("pair-failed"))
        see(el("new-command"))
        tap("new-command")
        see(el("command"))
        try await eventually("a new command") { self.el("command").label.contains("install.sh") && self.el("command").label != before }
        XCTAssertFalse(el("pair-expired").exists, "a code you asked to replace did not run out")
    }
}
