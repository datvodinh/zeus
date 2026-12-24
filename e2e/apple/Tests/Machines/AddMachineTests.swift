import XCTest

/// Add a Machine follows the pairing the broker reports on its code, on iPhone, iPad and the Mac: the machine asks, you
/// answer, it is ready; No says so and New Command gives a new code.
final class AddMachineTests: AppCase {
    private func openSheet() async throws -> String {
        try await broker.onboarded()
        try await launch()
        openMachines()
        tap("add-machine")
        let command = try await pairCommand()
        see(el("pair-time"))
        XCTAssertTrue(el("pair-time").label.contains("It works once, for"), el("pair-time").label)
        return command
    }

    func testTheSheetShowsEachStageUntilTheMachineIsReady() async throws {
        let command = try await openSheet()
        try await broker.pair(command, name: "linux-04")
        see(el("approve-machine"), 90)
        see(el("machine-fingerprint"))
        XCTAssertEqual(el("approve-add").label, "Yes, Add It")
        try await letIn()
        see(el("pair-online"), 90)
        see(text("linux-04 is ready"))
        tap("pair-done")
        gone(el("add-machine-sheet"))
    }

    func testNoSaysSoAndNewCommandGivesANewCode() async throws {
        let before = try await openSheet()
        try await broker.pair(before, name: "linux-05")
        see(el("approve-machine"), 90)
        tap("reject")
        see(el("pair-failed"))
        tap("new-command")
        see(el("command"))
        try await eventually("a new command") { self.el("command").label.contains("install.sh") && self.el("command").label != before }
        XCTAssertFalse(el("pair-expired").exists, "a code you asked to replace did not run out")
    }
}
