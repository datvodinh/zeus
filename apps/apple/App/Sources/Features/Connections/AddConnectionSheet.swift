import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AddConnectionSheet: View {
    @Environment(\.dismiss) private var dismiss
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var form = ConnectionForm()
    @State private var machines: [String] = []
    @State private var choosing = false
    @State private var refused = ""
    @State private var busy = false
    @FocusState private var naming: Bool

    var body: some View {
        Group {
            if choosing {
                SheetPage("Machines", width: 460, back: { withAnimation(.settle) { choosing = false } }) {
                    MachineSwitches(chosen: machines) { machines = $0 }
                }
            } else {
                main
            }
        }
        .region("add-credential-sheet")
    }

    private var main: some View {
        SheetPage("New Key", size: Kit.wide ? .fits : .tall, width: 460) {
            Rows {
                InputRow(label: "Name", text: $form.name, prompt: "stripe", id: "cred-name")
                    .focused($naming)
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                    #endif
            }
            TextField(
                "What it is for", text: $form.description,
                prompt: Text("What it is for. Agents read this, so no secrets here.").foregroundStyle(Theme.text3), axis: .vertical
            )
            .lineLimit(3...8)
            .field(lines: true)
            .accessibilityLabel("What it is for")
            .accessibilityIdentifier("conn-description")
            Rows("Values") {
                ForEach(Array(form.values.enumerated()), id: \.offset) { i, value in
                    ValueRow(value: $form.values[i], remove: form.values.count > 1 ? { form.values.remove(at: i) } : nil, name: value.key)
                }
                Cell("Add a Value") { withAnimation(.settle) { form.values.append(ConnectionForm.Value()) } }
                    .accessibilityIdentifier("conn-add-value")
            }
            .region("conn-values")
            if form.badKey { Refused(ConnectionWords.badKey) }
            Rows {
                InputRow(label: "Websites that get it", text: $form.hosts, prompt: "api.stripe.com", mono: true, id: "conn-hosts")
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                        .keyboardType(.URL)
                    #endif
                Cell("Machines", value: MachinesSheet.words(machines), chevron: true) { withAnimation(.settle) { choosing = true } }
                    .accessibilityIdentifier("conn-machines")
            }
            Refused(refused)
        } foot: {
            Button("Save", action: save).buttonStyle(.main.wide).disabled(!form.ready || busy).accessibilityIdentifier("sheet-primary")
        }
        .onAppear { naming = form.name.isEmpty }
    }

    private func save() {
        guard let client = model.client else { return }
        busy = true
        refused = ""
        let sent = form.sent
        let new = Connection.with {
            $0.kind = "connection"
            $0.name = sent.name
            $0.description_p = sent.description
            $0.hosts = ConnectionForm.hosts(sent.hosts)
            $0.machines = machines
        }
        let params = Params.credentialSet(Protocol_V1_CredentialSet(new, values: sent.values))
        Task {
            defer { busy = false }
            do {
                _ = try await client.send(params)
                await Stores.credentials.load(client)
                dismiss()
                nav.open(.credential(sent.name))
            } catch {
                refused = error.localizedDescription
            }
        }
    }
}

private struct ValueRow: View {
    @Binding var value: ConnectionForm.Value
    let remove: (() -> Void)?
    let name: String

    var body: some View {
        HStack(spacing: Kit.now.gap) {
            TextField("Name of the value", text: $value.key, prompt: Text("STRIPE_API_KEY").foregroundStyle(Theme.text3))
                .modifier(Capitals(text: $value.key))
                .accessibilityIdentifier("conn-key")
            SecureField("Value of \(name.isEmpty ? "it" : name)", text: $value.value, prompt: Text("Value").foregroundStyle(Theme.text3))
                .accessibilityIdentifier("conn-secret")
            if let remove {
                RoundButton("xmark", label: "Remove \(name.isEmpty ? "this value" : name)", size: Kit.pick(32, pad: 32, mac: 24), action: remove)
                    .padding(.trailing, Kit.pick(-8, pad: -8, mac: -6))
                    .padding(.vertical, -4)
            }
        }
        .textFieldStyle(.plain)
        .font(.role(.code))
        .foregroundStyle(Theme.text)
        .tint(Theme.accent)
        .autocorrectionDisabled()
        .row()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("conn-value")
    }
}
