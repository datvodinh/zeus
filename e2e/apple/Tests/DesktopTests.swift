import XCTest

/// A computer's desktops on iPhone: Machines > computer > Screen, the standing sandbox opened, watched and driven
/// (key bar with a held modifier), then handed back; and New Thread from a thread's menu.
final class DesktopTests: AppCase {
    func testOpenTheSandboxControlItAndHandBack() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let machine = try await broker.machine("mac-studio")
        try await launch()
        openMachines()
        tap("machine-card")
        tap("machine-screen")
        see(el("desktop-sandbox"), 30)
        tap("desktop-sandbox")
        tap("desktop-open")
        let control = el("desktop-control")
        see(control, 90)
        try await eventually("the sandbox is ready", 90) { control.isEnabled }
        control.tap()
        see(el("hand-back"))
        see(el("live-frame"), 30)
        try await eventually("you drive") { try await self.driver(machine) == "you" }
        el("screen-input").tap()
        tap("control-keyboard")
        see(el("key-bar"))
        tap("key-cmd")
        see(text("You\u{2019}re in control \u{00B7} \u{2318} held"))
        app.typeText("a")
        gone(text("You\u{2019}re in control \u{00B7} \u{2318} held"))
        tap("hand-back")
        see(el("desktop-control"))
        try await eventually("handed back") { try await self.driver(machine) == "none" }
    }

    func testNewThreadFromAThreadStartsAnOrdinaryThread() async throws {
        try XCTSkipIf(wide)
        _ = try await broker.project("Billing web")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02")
        try await launch()
        openChat("Billing web")
        send("start: fix the double submit")
        let chip = el("thread-chip")
        see(chip, 60)
        chip.tap()
        see(text("Patched: listen to pointerup only."), 60)
        tap("thread-more")
        let item = button("New Thread")
        see(item)
        item.tap()
        type("new-thread-goal", "Check the refund flow on Safari. Use the test account.")
        see(text("Check the refund flow on Safari"))
        tap("new-thread-start")
        see(el("thread-title-capsule"), 30)
        see(text("Check the refund flow on Safari"), 30)
    }

    private func driver(_ machine: String) async throws -> String {
        let r = try await broker.do(["desktopList": ["machine": machine]])
        let list = (r["desktops"] as? [String: Any])?["desktops"] as? [[String: Any]] ?? []
        return list.first?["driver"] as? String ?? ""
    }
}
