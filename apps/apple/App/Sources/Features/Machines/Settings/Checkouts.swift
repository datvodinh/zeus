import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// The folders on a worker that threads in their repository work in. Adding one confirms with your passkey, since a
/// sandboxed script sees it too; removing one asks nothing.
struct Checkouts: View {
    let machine: Protocol_V1_Machine
    let set: (Protocol_V1_MachineSettings) async -> Void
    @State private var adding = false
    @State private var typed = ""

    var body: some View {
        let s = machine.settings
        let held = s.applied.checkouts.checkouts
        // A daemon that takes other settings and is too old for checkouts says nothing of them.
        if s.applied.hasCheckouts {
            if !s.locked, !s.local.contains("checkouts") {
                Group2(head: "Checkouts") {
                    ForEach(paths, id: \.self) { path in
                        row(path, repo: held.first { $0.path == path }?.repo)
                        Sep()
                    }
                    Cell("Add Checkout\u{2026}", action: { adding = true }).accessibilityIdentifier("checkout-add")
                }
                .region("machine-checkouts")
                .alert("Let agents work in a folder on \(machine.name)?", isPresented: $adding) {
                    TextField("/home/me/src/web", text: $typed).autocorrectionDisabled().accessibilityIdentifier("checkout-path")
                    Button("Cancel", role: .cancel) { typed = "" }
                    Button("Continue", action: add)
                } message: {
                    Text("The top folder of a git repository there. Sandboxed scripts can read it too.")
                }
            } else if !held.isEmpty {
                Group2(head: "Checkouts") {
                    ForEach(Array(held.enumerated()), id: \.element.path) { i, c in
                        if i > 0 { Sep() }
                        Cell(c.repo, sub: c.path, value: "Set on this computer")
                    }
                }
                .region("machine-checkouts")
            }
        }
    }

    private var paths: [String] { machine.settings.chosen.checkouts.checkouts.map(\.path) }

    private func row(_ path: String, repo: String?) -> some View {
        let why = machine.settings.errors["checkouts:\(path)"]
        let waits = repo == nil && why == nil
        return VStack(alignment: .leading, spacing: 0) {
            Cell(repo ?? path, sub: repo != nil ? path : waits && !machine.online ? "When it is back online" : "") {
                HStack(spacing: 10) {
                    if waits, machine.online { ProgressView().controlSize(.small).accessibilityLabel("On its way") }
                    Button("Remove") { Task { await send(paths.filter { $0 != path }) } }
                        .buttonStyle(.pill)
                        .accessibilityLabel("Remove \(repo ?? path)")
                }
            }
            if repo == nil, let why { SettingError(why) }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checkout")
    }

    private func add() {
        let path = WorkerSetting.folder(typed)
        typed = ""
        if !path.isEmpty { Task { await send(paths.filter { $0 != path } + [path]) } }
    }

    private func send(_ paths: [String]) async {
        await set(.with { $0.checkouts.checkouts = paths.map { path in .with { $0.path = path } } })
    }
}
