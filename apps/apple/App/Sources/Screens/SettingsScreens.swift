import ClientKit
import SwiftUI

private let hours = (0..<24).map { String(format: "%02d:00", $0) }

private func hourLabel(_ v: String) -> String {
    let h = Int(v.prefix(2)) ?? 0
    return "\(h % 12 == 0 ? 12 : h % 12):00 \(h < 12 ? "AM" : "PM")"
}

private let quietOptions = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"]

private func quietLabel(_ v: String) -> String {
    v.isEmpty ? "Off" : v.split(separator: "-").map { hourLabel(String($0)).replacingOccurrences(of: ":00", with: "") }.joined(separator: " – ")
}

private let topicSets = ["threads,approvals", "threads,approvals,usage", "threads,approvals,usage,schedules", ""]

private func topicLabel(_ k: String) -> String {
    k.isEmpty ? "Off" : k.split(separator: ",").map { $0.prefix(1).uppercased() + $0.dropFirst() }.joined(separator: ", ")
}

private let envModes = [("ask_risky", "Ask for risky steps"), ("ask_installs", "Ask for installs and deploys"), ("ask_every", "Ask every step")]

/// Settings: General, Accounts, Approvals (brief, how you approve, defaults by environment, standing rules), Advanced.
/// A Settings window with tabs on the Mac, a list on iPhone and iPad.
struct SettingsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        Group {
            if let client = model.client, model.settings != nil {
                content.environment(client)
            } else {
                ProgressView()
            }
        }
        .task { await model.loadSettings() }
    }

    @ViewBuilder
    private var content: some View {
        #if os(macOS)
        TabView {
            Tab("General", systemImage: "gearshape") { Form { GeneralSettings() }.formStyle(.grouped) }
            Tab("Accounts", systemImage: "person.2") { Form { AccountsSettings() }.formStyle(.grouped) }
            Tab("Approvals", systemImage: "checkmark.shield") { Form { ApprovalSettings() }.formStyle(.grouped) }
                .accessibilityIdentifier("tab-approvals")
            Tab("Advanced", systemImage: "slider.horizontal.3") { Form { AdvancedSettings() }.formStyle(.grouped) }
        }
        .accessibilityIdentifier("settings")
        #else
        PhoneSettings()
        #endif
    }
}

struct PhoneSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var agents = 0
    @State private var creds: [Protocol_V1_CredentialInfo] = []

    var body: some View {
        let st = model.authState
        let fleet = client.fleet()
        Form {
            Section {
                NavigationLink {
                    Form { AccountsSettings() }.navigationTitle("Accounts")
                } label: {
                    HStack(spacing: 14) {
                        Text(Fmt.initials(st?.name ?? st?.email ?? "?"))
                            .font(.title3.weight(.semibold))
                            .frame(width: 54, height: 54)
                            .background(Circle().fill(Theme.surface3))
                        Text(st?.name ?? st?.email ?? "").font(.title3.weight(.semibold))
                    }
                }
                .accessibilityIdentifier("profile")
            }
            Section {
                Button { nav.open(.machines) } label: { LabeledContent("Machines", value: "\(fleet.machines.filter { $0.status == "approved" }.count)") }
                    .accessibilityIdentifier("go-machines")
                Button { nav.open(.agents) } label: { LabeledContent("Agents", value: "\(agents)") }
                    .accessibilityIdentifier("go-agents")
                Button { nav.open(.credentials) } label: { LabeledContent("Credentials", value: "\(creds.count)") }
                    .accessibilityIdentifier("go-credentials")
            }
            .foregroundStyle(Theme.text)
            Section {
                Button { nav.open(.credentials) } label: { LabeledContent("AI Accounts", value: aiAccounts.isEmpty ? "None" : aiAccounts) }
                LabeledContent("GitHub", value: st?.github ?? "—")
            }
            .foregroundStyle(Theme.text)
            if let s = model.settings {
                Section("Coordinator") { BriefPickers(s: s) }
                Section("Approvals") {
                    QuietPicker(s: s)
                    Toggle("Face ID for Production", isOn: Binding(get: { s.approveProdWith != "hold" }, set: { v in
                        var n = s
                        n.approveProdWith = v ? "hold_passkey" : "hold"
                        Task { await model.saveSettings(n) }
                    }))
                    .accessibilityIdentifier("face-id-prod")
                    NavigationLink("Approval Rules") { Form { ApprovalSettings() }.navigationTitle("Approvals") }
                }
                Section {
                    NavigationLink("General") { Form { GeneralSettings() }.navigationTitle("General") }
                    NavigationLink("Advanced") { Form { AdvancedSettings() }.navigationTitle("Advanced") }
                }
            }
        }
        .navigationTitle("Settings")
        .accessibilityIdentifier("settings-phone")
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task {
            if let a = try? await client.call(.agentList(.init()), { if case .agents(let x) = $0 { x } else { nil } }) { agents = a.agents.count }
            if let c = try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }) { creds = c.credentials }
        }
    }

    private var aiAccounts: String {
        var out: [String] = []
        if creds.contains(where: { $0.kind == "claude_token" || $0.provider == "anthropic" }) { out.append("Anthropic") }
        if creds.contains(where: { $0.provider == "openai" }) { out.append("OpenAI") }
        if creds.contains(where: { $0.provider == "openrouter" || ($0.kind == "api_key" && $0.provider.isEmpty) }) { out.append("API key") }
        return out.joined(separator: ", ")
    }
}

/// Settings rows save the whole Settings message with one field changed.
@MainActor
private func save(_ model: AppModel, _ s: AppSettings, _ change: (inout AppSettings) -> Void) {
    var n = s
    change(&n)
    Task { await model.saveSettings(n) }
}

struct BriefPickers: View {
    @Environment(AppModel.self) private var model
    let s: AppSettings

    var body: some View {
        let topics = s.briefTopics.joined(separator: ",")
        Picker("Daily Brief", selection: Binding(get: { s.briefTime }, set: { v in save(model, s) { $0.briefTime = v } })) {
            Text("Off").tag("")
            ForEach(hours, id: \.self) { Text(hourLabel($0)).tag($0) }
        }
        .accessibilityIdentifier("brief-time")
        Picker("Brief Topics", selection: Binding(get: { topics }, set: { v in
            save(model, s) { $0.briefTopics = v.isEmpty ? [] : v.split(separator: ",").map(String.init) }
        })) {
            ForEach(Array(Set([topics] + topicSets)).sorted(), id: \.self) { Text(topicLabel($0)).tag($0) }
        }
    }
}

struct QuietPicker: View {
    @Environment(AppModel.self) private var model
    let s: AppSettings

    var body: some View {
        Picker("Quiet Hours", selection: Binding(get: { s.quietHours }, set: { v in save(model, s) { $0.quietHours = v } })) {
            ForEach(Array(Set([s.quietHours] + quietOptions)).sorted(), id: \.self) { Text(quietLabel($0)).tag($0) }
        }
    }
}

struct GeneralSettings: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let s = model.settings {
            Picker("Time Zone", selection: Binding(get: { s.timeZone }, set: { v in save(model, s) { $0.timeZone = v } })) {
                ForEach(Array(Set([s.timeZone] + TimeZone.knownTimeZoneIdentifiers)).sorted(), id: \.self) { Text($0).tag($0) }
            }
            Picker("Model for New Threads", selection: Binding(get: { s.defaultWorkerModel }, set: { v in
                save(model, s) { $0.defaultWorkerModel = v }
            })) {
                ForEach(Array(Set([s.defaultWorkerModel, "opus", "sonnet", "haiku"])).filter { !$0.isEmpty }.sorted(), id: \.self) {
                    Text(Fmt.model($0)).tag($0)
                }
            }
            .accessibilityIdentifier("default-model")
        }
    }
}

struct AccountsSettings: View {
    @Environment(AppModel.self) private var model
    @State private var codes: [String] = []

    var body: some View {
        let st = model.authState
        Section("Sign In") {
            LabeledContent("Email", value: st?.email ?? "—")
            if let g = st?.github, !g.isEmpty {
                LabeledContent("GitHub", value: g)
            } else if st?.providers.github == true {
                LabeledContent("GitHub") { Button("Connect") { connect("github") } }
            }
            if st?.providers.apple == true {
                if st?.apple == true {
                    LabeledContent("Apple", value: "Connected")
                } else {
                    LabeledContent("Apple") { Button("Connect") { connect("apple") } }
                }
            }
        }
        Section("Passkeys") {
            LabeledContent(st?.passkeys.map { $0 > 0 ? "\($0) passkey\($0 == 1 ? "" : "s")" : "No passkey" } ?? "No passkey") {
                Button("Add Passkey") {
                    Task {
                        do {
                            codes = try await Passkeys.register(model: model, setupToken: nil)
                            model.show("Passkey added")
                            await model.refresh()
                        } catch {
                            model.show(error.localizedDescription)
                        }
                    }
                }
                .accessibilityIdentifier("add-passkey")
            }
        }
        if !codes.isEmpty {
            Section("Recovery Codes") {
                ForEach(codes, id: \.self) { Text($0).font(.system(.body, design: .monospaced)).textSelection(.enabled) }
            }
            .accessibilityIdentifier("recovery-codes")
        }
        Section {
            Button("Sign Out", role: .destructive) { Task { await model.signOut() } }
                .accessibilityIdentifier("sign-out")
            Button("Use Another Broker") { model.forgetBroker() }
        }
    }

    private func connect(_ provider: String) {
        Task {
            do {
                try await OAuth.signIn(provider, model: model, connect: true)
                await model.refresh()
            } catch {
                model.show(error.localizedDescription)
            }
        }
    }
}

struct ApprovalSettings: View {
    @Environment(AppModel.self) private var model
    @State private var rules: [Protocol_V1_RuleInfo] = []

    var body: some View {
        if let s = model.settings {
            Section("Coordinator") { BriefPickers(s: s) }
                .task { await loadRules() }
            Section("How You Approve") {
                Picker("Approve Production With", selection: Binding(get: { s.approveProdWith }, set: { v in
                    save(model, s) { $0.approveProdWith = v }
                })) {
                    #if os(macOS)
                    Text("Hold + Touch ID").tag("hold_passkey")
                    #else
                    Text("Hold + Face ID").tag("hold_passkey")
                    #endif
                    Text("Hold").tag("hold")
                }
                .accessibilityIdentifier("approve-prod-with")
                Toggle("Approvals on iPhone", isOn: Binding(get: { s.approvalsOnPhone }, set: { v in save(model, s) { $0.approvalsOnPhone = v } }))
                QuietPicker(s: s)
            }
            Section("Defaults by Environment") {
                ForEach(["dev", "staging", "prod"], id: \.self) { e in
                    Picker(Fmt.env(e), selection: Binding(get: { s.envDefaults[e] ?? "ask_risky" }, set: { v in
                        save(model, s) { $0.envDefaults[e] = v }
                    })) {
                        ForEach(e == "prod" ? envModes.filter { $0.0 == "ask_every" } : envModes, id: \.0) { Text($0.1).tag($0.0) }
                    }
                }
            }
            Section("Messages from Threads") {
                ForEach(["dev", "staging", "prod"], id: \.self) { e in
                    Picker(Fmt.env(e), selection: Binding(get: { (s.envInbound[e] ?? "").isEmpty ? (e == "prod" ? "ask" : "accept") : s.envInbound[e]! },
                                                          set: { v in save(model, s) { $0.envInbound[e] = v } })) {
                        Text("Accept").tag("accept")
                        Text("Ask").tag("ask")
                        Text("Refuse").tag("refuse")
                    }
                    .accessibilityIdentifier("inbound-\(e)")
                }
            }
            if !rules.isEmpty {
                Section("Standing Rules") {
                    ForEach(rules, id: \.id) { r in
                        HStack {
                            Text(r.pattern).font(.system(.body, design: .monospaced))
                            Text([r.harness.isEmpty ? "" : Fmt.harness(r.harness), r.env.isEmpty ? "" : Fmt.env(r.env)]
                                .filter { !$0.isEmpty }.map { " · " + $0 }.joined())
                            Spacer()
                            Text(r.expiresMs > 0 ? "\(max(0, Int(ceil(Double(r.expiresMs - Fmt.nowMs()) / 86_400_000)))) days left" : "No end")
                                .foregroundStyle(Theme.text2)
                        }
                        .swipeActions {
                            Button("Delete Rule", role: .destructive) { Task { await delete(r.id) } }
                        }
                        .contextMenu {
                            Button("Delete Rule", role: .destructive) { Task { await delete(r.id) } }
                        }
                        .accessibilityIdentifier("rule")
                    }
                }
                .accessibilityIdentifier("rules")
            }
        }
    }

    private func loadRules() async {
        guard let client = model.client else { return }
        if let r = try? await client.call(.ruleList(.init()), { if case .rules(let x) = $0 { x } else { nil } }) { rules = r.rules }
    }

    private func delete(_ id: String) async {
        if await model.run(.ruleDelete(.with { $0.id = id })) != nil { await loadRules() }
    }
}

struct AdvancedSettings: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let s = model.settings {
            Picker("Threads at Once per Subscription", selection: Binding(get: { Int(s.maxParallelPerSubscription) }, set: { v in
                save(model, s) { $0.maxParallelPerSubscription = Int32(v) }
            })) {
                ForEach(Array(Set([Int(s.maxParallelPerSubscription), 1, 2, 3, 4, 5, 8])).sorted(), id: \.self) { Text("\($0)").tag($0) }
            }
            Picker("API Key Spend a Day", selection: Binding(get: { Int(s.dailySpendCapUsd) }, set: { v in
                save(model, s) { $0.dailySpendCapUsd = Double(v) }
            })) {
                ForEach(Array(Set([Int(s.dailySpendCapUsd), 0, 5, 10, 20, 50, 100])).sorted(), id: \.self) {
                    Text($0 == 0 ? "No API key use" : "$\($0)").tag($0)
                }
            }
        }
    }
}
