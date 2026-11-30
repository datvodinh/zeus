import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Add an Agent: harness, then model and key, then machines and defaults.
struct AddAgentSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let saved: (Agent) -> Void
    @State private var step = 0
    @State private var harness = "opencode"
    @State private var agentModel = ""
    @State private var login = "api_key"
    @State private var loginEnv = ""
    @State private var machines: [String] = []
    @State private var autoTests = true
    @State private var autoEdits = true
    @State private var autoPackages = false
    @State private var max = 2
    @State private var newKey = false
    @State private var creds: [Credential] = []
    @State private var err = ""

    var body: some View {
        let keys = creds.filter { $0.kind == "api_key" }
        let approved = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        let hasSub = ["claude-code", "codex", "computer-use"].contains(harness)
        NavigationStack {
            Form {
                Sec { StepDots(count: 3, current: step) }.listRowBackground(Color.clear)
                switch step {
                case 0:
                    Sec("Harness") {
                        ForEach(harnessList, id: \.self) { h in
                            pick(Fmt.harness(h), harness == h) {
                                harness = h
                                agentModel = ""
                                login = ["claude-code", "codex", "computer-use"].contains(h) ? "subscription" : "api_key"
                            }
                            .accessibilityIdentifier("harness-\(h)")
                        }
                    }
                case 1:
                    Sec {
                        ModelCell(harness: harness, selected: agentModel) { agentModel = $0 }
                    }
                    Sec("Key") {
                        if hasSub {
                            pick(subscriptionName[providerOf(harness)] ?? "Subscription", login == "subscription") { login = "subscription" }
                        }
                        ForEach(keys, id: \.key) { k in
                            pick(k.name, login == "api_key" && loginEnv == k.name, mono: true) {
                                login = "api_key"
                                loginEnv = k.name
                            }
                        }
                        Button("Add a New Key…") { newKey = true }.foregroundStyle(Theme.text)
                    }
                default:
                    Sec("Can Run On") {
                        ForEach(approved, id: \.self) { m in
                            Toggle(
                                m,
                                isOn: Binding(
                                    get: { machines.contains(m) },
                                    set: { on in
                                        machines = on ? machines + [m] : machines.filter { $0 != m }
                                    }))
                        }
                    }
                    Sec("Without Asking, on Dev") {
                        Toggle("Run Tests and Linters", isOn: $autoTests)
                        Toggle("Edit Files, Open PRs", isOn: $autoEdits)
                        Toggle("Install Packages", isOn: $autoPackages)
                    }
                    Sec {
                        Picker("Threads at Once", selection: $max) { ForEach(1...5, id: \.self) { Text("\($0)").tag($0) } }
                    }
                }
                if !err.isEmpty { Sec { Text(err).foregroundStyle(Theme.danger) } }
            }
            .boardForm()
            .region("add-agent-sheet")
            .navigationTitle("Add an Agent")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(step > 0 ? "Back" : "Cancel") { if step > 0 { step -= 1 } else { dismiss() } }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(step == 2 ? "Add Agent" : "Continue") {
                        if step == 1, machines.isEmpty { machines = approved }
                        if step == 2 { Task { await save(all: approved) } } else { step += 1 }
                    }
                    .disabled(step == 1 && login == "api_key" && loginEnv.isEmpty)
                    .accessibilityIdentifier("sheet-primary")
                }
            }
        }
        .presentationDetents([.large])
        .sheetStyle()
        .sheetSize(520, 480)
        .sheet(isPresented: $newKey) {
            AddCredentialSheet(initialKind: "api_key") { k in
                newKey = false
                login = "api_key"
                loginEnv = k.split(separator: ":").dropFirst().first.map(String.init) ?? ""
                Task { creds = await loadCredentials(client) }
            }
        }
        .task { creds = await loadCredentials(client) }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func pick(_ label: String, _ on: Bool, mono: Bool = false, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack {
                Text(label).font(mono ? .system(.body, design: .monospaced) : .body)
                Spacer()
                if on { Image(systemName: "checkmark") }
            }
        }
        .foregroundStyle(Theme.text)
    }

    private func save(all: [String]) async {
        let a = Agent.with {
            $0.harness = harness
            $0.model = agentModel
            $0.login = login
            $0.loginEnv = login == "api_key" ? loginEnv : ""
            $0.machines = Set(machines) == Set(all) ? [] : machines
            $0.maxParallel = Int32(max)
            $0.autoTests = autoTests
            $0.autoEdits = autoEdits
            $0.autoPackages = autoPackages
        }
        do {
            let r = try await client.call(.agentSet(.with { $0.agent = a }), { if case .agents(let x) = $0 { x } else { nil } })
            if let last = r.agents.last { saved(last) }
        } catch {
            err = error.localizedDescription
        }
    }
}
