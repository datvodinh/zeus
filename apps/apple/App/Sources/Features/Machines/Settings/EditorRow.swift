import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The editor a worker offers. On is a terminal there, so it confirms with your passkey; off asks nothing.
struct EditorRow: View {
    let machine: Protocol_V1_Machine
    let set: (Protocol_V1_MachineSettings) async -> Void
    @State private var license = false

    var body: some View {
        let s = machine.settings
        let applied = s.applied.hasEditor ? s.applied.editor : "off"
        let chosen = s.chosen.hasEditor ? s.chosen.editor : nil
        let row = machine.standing(.editor, chosen: chosen, applied: applied)
        let now = chosen ?? applied
        if let missing = missing(row, now) {
            Cell("Editor", value: missing).accessibilityIdentifier("setting-editor")
        } else {
            SettingCell(label: "Editor", standing: row, value: WorkerSetting.editorName(applied), id: "setting-editor") {
                SettingPicker(
                    label: "Editor", now: now,
                    options: WorkerSetting.editorNames(found: s.editors, now: now).map { ($0, WorkerSetting.editorName($0)) },
                    id: "setting-editor-pick"
                ) { name in
                    if name == "vscode" { license = true } else { choose(name) }
                }
            }
            .confirmationDialog("Turn on the editor on \(machine.name)?", isPresented: $license, titleVisibility: .visible) {
                Button("Turn On") { choose("vscode") }
            } message: {
                Text("You accept Microsoft's license for the VS Code server.")
            }
        }
    }

    private func choose(_ name: String) {
        Task { await set(.with { $0.editor = name }) }
    }

    /// Why there is nothing to choose; nil when there is.
    private func missing(_ row: WorkerSetting.Standing, _ now: String) -> String? {
        if row == .local || row == .locked { return nil }
        if machine.os == "windows" { return "Not available on Windows" }
        if !machine.settings.editorAddress { return "Not set up on the server" }
        return machine.settings.editors.isEmpty && now == "off" ? "Not installed" : nil
    }
}
