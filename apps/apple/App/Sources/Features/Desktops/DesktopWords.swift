import AppRules
import CoreFFI
import SwiftUI

extension DesktopVm {
    var agent: String { driverHarness.isEmpty ? "An agent" : Fmt.harness(driverHarness) }

    var doing: String {
        if state == "off" { return "Off" }
        if state == "booting" { return "Starting" }
        if driver == "you" { return "You have control" }
        if !threadTitle.isEmpty { return threadTitle }
        return driver == "agent" ? "\(agent) is using it" : "Nothing running"
    }

    var pixels: CGSize { CGSize(width: width > 0 ? Int(width) : 1280, height: height > 0 ? Int(height) : 800) }

    func isLocked(_ machines: [MachineVm]) -> Bool { kind == "host" && machines.first { $0.id == machine }?.hostOn != true }

    fileprivate var rank: Int { state == "ready" ? ["agent": 0, "you": 1][driver] ?? 2 : 3 }
}

extension [DesktopVm] {
    func real(on machine: String) -> DesktopVm? { first { $0.kind == "host" && $0.machine == machine } }

    func find(_ id: String) -> DesktopVm? { first { $0.id == id } ?? first { !$0.run.isEmpty && "run:\($0.run)" == id } }

    var ordered: [DesktopVm] { sorted { ($0.rank, $0.title) < ($1.rank, $1.title) } }
}

extension CGSize {
    func pixel(at p: CGPoint, in view: CGSize) -> CGPoint {
        let scale = max(min(view.width / max(width, 1), view.height / max(height, 1)), 0.01)
        let x = (p.x - (view.width - width * scale) / 2) / scale
        let y = (p.y - (view.height - height * scale) / 2) / scale
        return CGPoint(x: min(max(0, x), width).rounded(), y: min(max(0, y), height).rounded())
    }
}

extension ScreenInputEvent {
    @MainActor static var paste: Self? {
        #if os(iOS)
            let text = UIPasteboard.general.string ?? ""
        #else
            let text = NSPasteboard.general.string(forType: .string) ?? ""
        #endif
        return text.isEmpty ? nil : Self(action: "paste", text: text)
    }
}
