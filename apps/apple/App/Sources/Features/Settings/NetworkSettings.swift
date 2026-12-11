import ClientKit
import DesignSystem
import SwiftUI

/// Settings > Network: hosts no agent reaches, and Only Listed Hosts. Every change saves at once; a refused entry
/// keeps its text and shows the broker's line under the field.
struct NetworkSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(\.groupFill) private var fill
    @State private var text = ""
    @State private var refusal = ""

    var body: some View {
        if let s = model.settings {
            let blocked = s.network.blocked
            Section {
                ForEach(blocked, id: \.self) { h in
                    HStack {
                        Text(h).font(Theme.F.monoBody).lineLimit(1)
                        Spacer()
                        Button("Remove", role: .destructive) { save(s, blocked: blocked.filter { $0 != h }) }
                            .buttonStyle(.borderless)
                            .accessibilityLabel("Remove \(h)")
                    }
                    .accessibilityIdentifier("blocked-host")
                }
                HStack {
                    field(s)
                    Button("Add") { add(s) }
                        .buttonStyle(.borderless)
                        .disabled(text.trimmingCharacters(in: .whitespaces).isEmpty)
                        .accessibilityIdentifier("add-host-save")
                }
                if !refusal.isEmpty {
                    Text(refusal).font(Theme.F.status).foregroundStyle(Theme.danger).accessibilityIdentifier("add-host-error")
                }
            } header: {
                head("Blocked Hosts")
            } footer: {
                note("Cloud metadata and link-local addresses are always blocked.")
            }
            .listRowBackground(fill ?? Theme.group)
            Section {
                Toggle(isOn: Binding(get: { s.network.onlyListedHosts }, set: { v in save(s, listed: v) })) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("Only Listed Hosts")
                        Text("Agents then reach only the model providers, code hosts and package registries, and the hosts a schedule names.")
                            .font(Theme.F.status)
                            .foregroundStyle(Theme.text2)
                    }
                }
                .accessibilityIdentifier("only-listed-hosts")
            } footer: {
                note("Off by default: agents reach any host but the blocked ones.")
            }
            .listRowBackground(fill ?? Theme.group)
        }
    }

    private func field(_ s: AppSettings) -> some View {
        TextField("Add a Host", text: $text, prompt: Text("Add a Host: name, address or *.pattern"))
            .font(Theme.F.monoBody)
            .autocorrectionDisabled()
            #if os(iOS)
                .textInputAutocapitalization(.never)
                .keyboardType(.URL)
            #endif
            .onSubmit { add(s) }
            .onChange(of: text) { refusal = "" }
            .accessibilityIdentifier("add-host")
    }

    private func head(_ t: String) -> some View {
        Text(t).font(Theme.F.header).foregroundStyle(Theme.text2).textCase(nil)
    }

    private func note(_ t: String) -> some View {
        Text(t).font(Theme.F.status).foregroundStyle(Theme.text3)
    }

    private func add(_ s: AppSettings) {
        let host = text.trimmingCharacters(in: .whitespaces)
        guard !host.isEmpty else { return }
        if s.network.blocked.contains(host) {
            text = ""
            return
        }
        var n = s
        n.network.blocked.append(host)
        Task {
            if let line = await model.saveSettings(n, refusal: true) {
                refusal = line
            } else {
                text = ""
                await model.loadSettings()
            }
        }
    }

    private func save(_ s: AppSettings, blocked: [String]? = nil, listed: Bool? = nil) {
        var n = s
        if let blocked { n.network.blocked = blocked }
        if let listed { n.network.onlyListedHosts = listed }
        Task { await model.saveSettings(n) }
    }
}
