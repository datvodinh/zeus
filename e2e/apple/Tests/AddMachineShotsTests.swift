import XCTest

/// The Add a Machine boards (component 52) on iPhone: the sheet's two steps and its Agents page, first run's command
/// and waiting computer, and a waiting computer's own page; then the same at the largest Text size, where the buttons
/// stay pinned. Runs only with shots on.
final class AddMachineShotsTests: ShotCase {
    override func setUp() async throws {
        try XCTSkipUnless(shots)
        try XCTSkipIf(wide)
        try await super.setUp()
    }

    func testTheSheet() async throws {
        try await sheet(suffix: "", textSize: nil)
    }

    func testTheSheetAtTheLargestTextSize() async throws {
        try await sheet(suffix: "Large", textSize: 4)
    }

    private func sheet(suffix: String, textSize: Int?) async throws {
        try await broker.onboarded()
        try await launch(textSize: textSize)
        openMachines()
        tap("add-machine")
        see(el("command"))
        try await eventually("the command is there") { self.el("command").label.contains("install.sh") }
        shot("AddMachine" + suffix)
        print("SIZE segments \(el("pair-os").frame) copy \(el("copy-command").frame)")
        tap("copy-command")
        let copied = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        copied.name = "PAddMachineCopied" + suffix
        copied.lifetime = .keepAlways
        add(copied)
        try await broker.pair(el("command").label, name: "linux-03")
        see(el("approve-machine"), 90)
        shot("AddMachineApprove" + suffix)
        print("SIZE env \(el("approve-env").frame) reject \(el("reject").frame) approve \(el("approve-add").frame) screen \(app.frame)")
        if !el("approve-agents").isHittable { app.swipeUp() }
        tap("approve-agents")
        see(el("approve-agents-page"))
        shot("AddMachineAgents" + suffix)
        tap("agents-back")
        see(el("approve-machine"))
        tap("add-machine-close")
        gone(el("add-machine-sheet"))
        tap("machine-card")
        see(el("approve-machine"))
        shot("MachineWaiting" + suffix)
        if !el("approve-agents").isHittable { app.swipeUp() }
        tap("approve-agents")
        see(el("approve-agents-page"))
        shot("MachineWaitingAgents" + suffix)
    }
}
