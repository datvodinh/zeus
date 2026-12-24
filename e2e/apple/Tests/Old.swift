import XCTest

extension AppCase {
    var shots: Bool { false }
    func needsYou() -> XCUIElement { asking() }
    func backFrom(_ title: String) { leave() }
    func panelTab(_ name: String) { tap("overview-\(name.lowercased())") }
    func openConnections() { openMachines("connections") }
    func addMachine() { tap("add-machine") }
    func dismissSheet() { leave() }
    func back() { leave() }
    func hideKeyboard() { keyboardAway() }
    func landscape() {
        #if os(iOS)
            if wide { XCUIDevice.shared.orientation = .landscapeLeft }
        #endif
    }
    func seed() async throws {
        _ = try await broker.project("Billing web")
        _ = try await broker.project("Docs site")
        try await broker.coordinator(Scenarios.coordinator)
        try await broker.machine("linux-02", repos: ["acme/billing-web", "acme/docs"])
    }
}
