import ClientKit
import DesignSystem
import SwiftUI

/// What is left to finish on a computer, as its daemon found: gone once the list is empty. Copy puts a command on the
/// clipboard; nothing runs from the app.
struct MachineSetup: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let machine: String

    var body: some View {
        let items = client.workers.first { $0.id == machine }?.setup ?? []
        Group {
            if !items.isEmpty {
                VStack(alignment: .leading, spacing: 6) {
                    Group2(head: "Finish Setup") {
                        ForEach(Array(items.enumerated()), id: \.element.key) { i, it in
                            if i > 0 { Sep() }
                            row(it)
                        }
                    }
                    Text("Checked when the computer starts and every hour after.")
                        .font(Theme.F.caption).foregroundStyle(Theme.text3)
                        .padding(.horizontal, 12)
                }
                .region("machine-setup")
            }
        }
        // A daemon that comes back (under a service now, say) sends its list again: ask then too.
        .task(id: "\(machine)/\(client.fleet().machines.first { $0.id == machine }?.online ?? false)") {
            _ = try? await client.loadWorkers()
        }
    }

    private func row(_ it: Protocol_V1_SetupItem) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(it.title).font(Theme.F.body).foregroundStyle(Theme.text)
            if !it.text.isEmpty {
                Text(it.text).font(Theme.F.sub).foregroundStyle(Theme.text2)
            }
            if !it.command.isEmpty {
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    Text(it.command).font(Theme.F.mono).foregroundStyle(Theme.text2).textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    Button("Copy") {
                        Clipboard.copy(it.command)
                        model.show("Copied")
                    }
                    .buttonStyle(.pill)
                    .accessibilityIdentifier("setup-\(it.key)-copy")
                }
                .padding(.top, 4)
            }
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("setup-\(it.key)")
    }
}
