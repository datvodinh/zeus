import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct EditorRow: View {
    private enum Help: String, Identifiable {
        case install, server

        var id: String { rawValue }
    }

    let machine: Protocol_V1_Machine
    let set: (Protocol_V1_MachineSettings) -> Void
    @State private var asking: SheetKey?
    @State private var help: Help?

    var body: some View {
        VStack(spacing: 0) { row }
            .sheet(item: $help) { help in
                switch help {
                case .install: InstallEditorSheet(machine: machine.name, windows: machine.os == "windows")
                case .server: ServerEditorSheet()
                }
            }
            .sheet(item: $asking) { name in
                PasskeySheet(
                    title: machine.name, question: WorkerSetting.editorQuestion(name.id, installs: machine.settings.installs), id: "editor-on",
                    change: machine.changing(.with { $0.editor = name.id })
                ) {
                    if name.id == "vscode" { Lead("You accept Microsoft\u{2019}s license for the VS Code server.") }
                }
            }
    }

    @ViewBuilder private var row: some View {
        let s = machine.settings
        let applied = s.applied.hasEditor ? s.applied.editor : "off"
        let chosen = s.chosen.hasEditor ? s.chosen.editor : nil
        let row = machine.standing(.editor, chosen: chosen, applied: applied)
        let now = chosen ?? applied
        if row.isYours, !s.editorAddress {
            Cell("VS Code", value: "Not set up on the server", chevron: true) { help = .server }.accessibilityIdentifier("setting-editor")
        } else if row.isYours, s.editors.isEmpty, s.installs.isEmpty, now == "off" {
            Cell("VS Code", value: "Not installed", chevron: true) { help = .install }.accessibilityIdentifier("setting-editor")
        } else {
            let names = WorkerSetting.editorNames(found: s.editors, installs: s.installs, now: now)
            SettingPick(
                label: "VS Code", row: row, value: WorkerSetting.editorName(applied), now: now,
                options: names.map { ($0, WorkerSetting.editorChoice($0, installs: s.installs, now: now)) }, id: "setting-editor",
                off: Set(names.dropFirst()).subtracting(s.editors + s.installs)
            ) { name in
                if name == "off" { set(.with { $0.editor = name }) } else { asking = SheetKey(id: name) }
            }
        }
    }
}

private struct InstallEditorSheet: View {
    let machine: String
    let windows: Bool

    var body: some View {
        SheetPage("Install an Editor", width: 460) {
            Lead("Run this on \(machine). It shows here within the hour.")
            CommandBox(text: windows ? "winget install Microsoft.VisualStudioCode" : "curl -fsSL https://code-server.dev/install.sh | sh", copies: true)
            Lead(windows ? "Then sign out of Windows and in again, so the machine finds it." : "VS Code and OpenVSCode Server work too.")
        }
        .region("editor-install")
    }
}

private struct ServerEditorSheet: View {
    @Environment(Client.self) private var client

    var body: some View {
        SheetPage("Editors on the Server", width: 460) {
            Lead("Point a second host name at the server and name it in the server\u{2019}s .env.")
            CommandBox(text: "EDITOR_HOST=editor.\(client.base.host() ?? "")", copies: true)
            Lead("Then restart it.")
            CommandBox(text: "mise run up", copies: true)
        }
        .region("editor-server")
    }
}
