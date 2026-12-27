import ClientKit
import DesignSystem
import SwiftUI

struct NetworkRows: View {
    @Environment(AppModel.self) private var model
    @State private var refused = ""

    var body: some View {
        if let s = model.settings {
            VStack(alignment: .leading, spacing: 6) {
                Rows("Blocked websites") {
                    WordRows(
                        words: s.network.blocked, prompt: "Add a website", ids: (word: "blocked-host", add: "add-host"), add: add,
                        remove: { host in model.changeSettings { $0.network.blocked.removeAll { $0 == host } } })
                }
                if !refused.isEmpty { Note(refused, danger: true).accessibilityIdentifier("add-host-error") }
            }
            .region("blocked-hosts")
            Rows {
                ToggleCell(
                    "Block all other websites", sub: "Except models, code and packages",
                    isOn: Binding(get: { s.network.onlyListedHosts }, set: { v in model.changeSettings { $0.network.onlyListedHosts = v } }),
                    id: "only-listed-hosts")
            }
        }
    }

    private func add(_ host: String) async -> Bool {
        refused = ""
        guard var next = model.settings, !next.network.blocked.contains(host) else { return true }
        next.network.blocked.append(host)
        refused = await model.saveSettings(next, refusal: true) ?? ""
        return refused.isEmpty
    }
}
