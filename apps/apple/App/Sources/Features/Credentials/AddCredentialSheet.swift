import ClientKit
import DesignSystem
import SwiftUI

/// Add a Credential: its type, then for a connection Add Connection; for the others its name and value, then who can
/// lease it.
struct AddCredentialSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    var initialKind = "connection"
    let saved: (String) -> Void
    @State private var step = 0
    @State private var kind = ""
    @State private var name = ""
    @State private var value = ""
    @State private var user = ""
    @State private var show = false
    @State private var scope = Scope()
    @State private var busy = false
    @State private var err = ""

    private let types = [
        ("connection", "Connection", "link"), ("env_var", "Environment Variable", "terminal"), ("ssh_key", "SSH Key", "lock"),
        ("login", "Login", "person.2")
    ]

    var body: some View {
        let k = kind.isEmpty ? initialKind : kind
        NavigationStack {
            if k == "connection", step > 0 {
                AddConnection(back: { step = 0 }, saved: saved)
            } else {
                credential(k)
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 480)
    }

    private func credential(_ k: String) -> some View {
        Form {
            Sec { StepDots(count: k == "connection" ? 2 : 3, current: step) }
                .listRowBackground(Color.clear)
            switch step {
            case 0:
                Sec("Type") {
                    ForEach(types, id: \.0) { t in
                        Button {
                            kind = t.0
                        } label: {
                            HStack {
                                Label(t.1, systemImage: t.2)
                                Spacer()
                                if k == t.0 { Image(systemName: "checkmark").accessibilityHidden(true) }
                            }
                        }
                        .foregroundStyle(Theme.text)
                        .accessibilityAddTraits(k == t.0 ? .isSelected : [])
                        .accessibilityIdentifier("type-\(t.0)")
                    }
                }
            case 1:
                Sec {
                    TextField("Name", text: $name, prompt: Text(k == "env_var" ? "GITHUB_TOKEN" : ""))
                        .font(Theme.F.monoBody)
                        .autocorrectionDisabled()
                        .accessibilityIdentifier("cred-name")
                    if k == "login" {
                        TextField("Username", text: $user).autocorrectionDisabled()
                    }
                    if k == "ssh_key" {
                        TextField("Private Key", text: $value, axis: .vertical)
                            .lineLimit(6...12)
                            .font(Theme.F.monoBody)
                            .accessibilityIdentifier("cred-value")
                    } else {
                        HStack {
                            Group {
                                if show { TextField(valueLabel(k), text: $value) } else { SecureField(valueLabel(k), text: $value) }
                            }
                            .font(Theme.F.monoBody)
                            .autocorrectionDisabled()
                            .accessibilityIdentifier("cred-value")
                            Button {
                                show.toggle()
                            } label: {
                                Image(systemName: show ? "eye.slash" : "eye")
                            }
                            .buttonStyle(.plain)
                            .foregroundStyle(Theme.text2)
                            .accessibilityLabel(show ? "Hide" : "Show")
                        }
                    }
                }
            default:
                ScopeFields(scope: $scope)
            }
            if !err.isEmpty {
                Sec { Text(err).foregroundStyle(Theme.danger) }
            }
        }
        .boardForm()
        .region("add-credential-sheet")
        .navigationTitle("Add a Credential")
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button(step > 0 ? "Back" : "Cancel") { if step > 0 { step -= 1 } else { dismiss() } }
            }
            ToolbarItem(placement: .confirmationAction) {
                Button(step == 2 ? "Save Credential" : "Continue") {
                    if step == 2 { Task { await save(k) } } else { step += 1 }
                }
                .disabled(busy || (step == 1 && (name.trimmingCharacters(in: .whitespaces).isEmpty || value.trimmingCharacters(in: .whitespaces).isEmpty)))
                .accessibilityIdentifier("sheet-primary")
            }
        }
    }

    private func valueLabel(_ k: String) -> String { k == "login" ? "Password" : "Value" }

    private func save(_ k: String) async {
        busy = true
        err = ""
        defer { busy = false }
        let n = name.trimmingCharacters(in: .whitespaces)
        let req = Protocol_V1_CredentialSet.with {
            $0.kind = k
            $0.name = n
            $0.value = k == "login" ? "\(user)\n\(value)" : value
            $0.machines = scope.machines
            $0.agents = scope.agents
            $0.leaseS = scope.leaseS
        }
        guard let client = model.client else { return }
        do {
            try await client.send(.credentialSet(req))
            model.show("Credential saved")
            saved("\(k):\(n)")
        } catch {
            err = error.localizedDescription
        }
    }
}
