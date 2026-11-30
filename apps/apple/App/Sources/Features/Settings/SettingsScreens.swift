import ClientKit
import DesignSystem
import SwiftUI

private let hours = (0..<24).map { String(format: "%02d:00", $0) }

private let quietOptions = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"]

private func quietLabel(_ v: String) -> String {
    v.isEmpty ? "Off" : v.split(separator: "-").joined(separator: "\u{2013}")
}

private let topicSets = ["threads,approvals", "threads,approvals,usage", "threads,approvals,usage,schedules", ""]

private func topicLabel(_ k: String) -> String {
    k.isEmpty ? "Off" : k.split(separator: ",").map { $0 == "approvals" ? "Questions" : $0.prefix(1).uppercased() + $0.dropFirst() }
        .joined(separator: ", ")
}

private let envModes = [("auto", "Work on their own"), ("ask_installs", "Ask for installs and deploys"), ("ask_every", "Ask every step")]

/// Settings: your accounts, text size, questions, notifications and the daily brief, General and Advanced, Sign Out.
/// The Account sheet on iPhone and iPad; the same groups in the Settings window on the Mac (mac-spec, Settings).
struct SettingsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        Group {
            if let client = model.client {
                Loading(ready: model.settings != nil, failed: client.loadFailure("settings", loaded: model.settings != nil, model: model)) {
                    content
                } skeleton: {
                    CellsSkeleton(groups: [2, 3, 2])
                }
                .environment(client)
            } else {
                CellsSkeleton(groups: [2, 3, 2])
            }
        }
        .task { await model.loadSettings() }
    }

    @ViewBuilder
    private var content: some View {
        #if os(macOS)
        NavigationStack { PhoneSettings() }.region("settings")
        #else
        PhoneSettings()
        #endif
    }
}

/// iPhone: the Account sheet from the Projects avatar. Your name with your accounts, then Face ID for production,
/// quiet hours, notifications and the daily brief, the rest of Settings, and Sign Out in red.
struct AccountSheet: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            SettingsScreen()
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        Button("Done") { dismiss() }.accessibilityIdentifier("account-done")
                    }
                }
        }
        .environment(\.inSheet, true)
        .environment(\.groupFill, Theme.bg3)
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
    }
}

/// Account > Text size: a small A, five steps, a large A. The whole app follows each step live.
struct TextSizeRow: View {
    @State private var scale = TextScale.shared

    var body: some View {
        let last = Double(TextScale.sizes.count - 1)
        HStack(spacing: 14) {
            Text(verbatim: "A").font(.system(size: 15)).foregroundStyle(Theme.text2).accessibilityHidden(true)
            Slider(value: Binding(get: { Double(scale.step) }, set: { scale.step = Int($0.rounded()) }), in: 0...last, step: 1) {
                Text("Text size")
            } tick: { SliderTick($0) }
                .tint(Theme.text)
                .accessibilityLabel("Text size")
                .accessibilityValue("\(scale.step + 1) of \(TextScale.sizes.count)")
                .accessibilityIdentifier("text-size")
            Text(verbatim: "A").font(.system(size: 25)).foregroundStyle(Theme.text2).accessibilityHidden(true)
        }
        .padding(.horizontal, 16)
        .frame(minHeight: Theme.S.cellHeight)
        .sensoryFeedback(.selection, trigger: scale.step)
    }
}

struct PhoneSettings: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    @State private var creds: [Protocol_V1_CredentialInfo] = []
    #if os(macOS)
    @AppStorage("menuBar") private var menuBar = true
    private static let title = "Settings", unlock = "Touch ID for production", updates = "Updates"
    #else
    private static let title = "Account", unlock = "Face ID for production", updates = "Notifications"
    #endif

    var body: some View {
        let st = model.authState
        Page {
            Group2 {
                NavigationLink {
                    Form { AccountsSettings() }.boardForm().navigationTitle("Accounts")
                } label: {
                    HStack(spacing: 14) {
                        Text(String((st?.name ?? st?.email ?? "?").trimmingCharacters(in: .whitespaces).prefix(1)).uppercased())
                            .font(.scaled(size: 20, weight: .semibold))
                            .frame(width: 54, height: 54)
                            .background(Circle().fill(Theme.bg4))
                        VStack(alignment: .leading, spacing: 2) {
                            Text(st?.name ?? st?.email ?? "").font(Theme.F.name).lineLimit(1)
                            Text(accountsLine(st?.github ?? "")).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
                        }
                        Spacer()
                        Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3)
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 12)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("profile")
            }
            Group2 { TextSizeRow() }
            if let s = model.settings {
                Group2(head: "Questions") {
                    #if os(macOS)
                    NavigationLink { Form { ApprovalSettings() }.boardForm().navigationTitle("Agents Ask Before") } label: {
                        Cell("Agents Ask Before", chevron: true) { EmptyView() }
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("ask-before")
                    Sep()
                    #endif
                    ToggleCell(label: Self.unlock, isOn: Binding(get: { s.approveProdWith != "hold" }, set: { v in
                        save(model, s) { $0.approveProdWith = v ? "hold_passkey" : "hold" }
                    }), id: "face-id-prod")
                }
                Group2(head: Self.updates) {
                    NavigationLink {
                        ScrollView {
                            Group2 {
                                #if os(iOS)
                                Cell("Notification Settings", action: {
                                    if let u = URL(string: UIApplication.openNotificationSettingsURLString) { openURL(u) }
                                })
                                Sep()
                                #endif
                                PickCell(label: "Quiet Hours", selection: Binding(get: { model.settings?.quietHours ?? "" }, set: { v in
                                    if let cur = model.settings { save(model, cur) { $0.quietHours = v } }
                                }), options: Array(Set([s.quietHours] + quietOptions)).sorted().map { ($0, quietLabel($0)) })
                            }
                            .padding(.top, 4)
                            .padding(.horizontal, Theme.S.edge)
                        }
                        .screen()
                        .navigationTitle("Notifications")
                        .inlineTitle()
                    } label: {
                        Cell("Notifications", sub: s.quietHours.isEmpty ? "" : "Quiet \(quietLabel(s.quietHours))", chevron: true) { EmptyView() }
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("notifications")
                    Sep()
                    #if os(macOS)
                    NavigationLink { Form { BriefPickers(s: s) }.boardForm().navigationTitle("Daily brief") } label: {
                        Cell("Daily brief") { Text(verbatim: s.briefTime.isEmpty ? "Off" : s.briefTime).font(Theme.mono(15)) }
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("brief-time")
                    Sep()
                    ToggleCell(label: "Show in menu bar", isOn: $menuBar, id: "show-menu-bar")
                    #else
                    PickCell(label: "Daily Brief", selection: Binding(get: { s.briefTime }, set: { v in save(model, s) { $0.briefTime = v } }),
                             options: [("", "Off")] + hours.map { ($0, $0) }, id: "brief-time")
                    Sep()
                    let topics = s.briefTopics.joined(separator: ",")
                    PickCell(label: "Brief Topics", selection: Binding(get: { topics }, set: { v in
                        save(model, s) { $0.briefTopics = v.isEmpty ? [] : v.split(separator: ",").map(String.init) }
                    }), options: Array(Set([topics] + topicSets)).sorted().map { ($0, topicLabel($0)) })
                    #endif
                }
                #if os(iOS)
                Group2 {
                    NavigationLink { Form { GeneralSettings() }.boardForm().navigationTitle("General") } label: {
                        Cell("General", chevron: true) { EmptyView() }
                    }
                    .buttonStyle(.plain)
                    Sep()
                    NavigationLink { Form { AdvancedSettings() }.boardForm().navigationTitle("Advanced") } label: {
                        Cell("Advanced", chevron: true) { EmptyView() }
                    }
                    .buttonStyle(.plain)
                }
                #endif
            }
            Group2 {
                Button { Task { await model.signOut() } } label: {
                    Text("Sign Out")
                        .font(Theme.F.body)
                        .foregroundStyle(Theme.danger)
                        .frame(maxWidth: .infinity)
                        .frame(minHeight: Theme.S.cellHeight)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("sign-out")
            }
        }
        .navigationTitle(Self.title)
        .inlineTitle()
        .region("settings-phone")
        .task {
            if let c = try? await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }) { creds = c.credentials }
        }
    }

    private func accountsLine(_ github: String) -> String {
        ([github.isEmpty ? "" : "GitHub \(github)"] + (aiAccounts.isEmpty ? [] : [aiAccounts])).filter { !$0.isEmpty }.joined(separator: " \u{00B7} ")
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
            ForEach(hours, id: \.self) { Text($0).tag($0) }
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
            ModelCell(label: "Model for New Threads", harness: "claude-code", selected: s.defaultWorkerModel, id: "default-model") { v in
                save(model, s) { $0.defaultWorkerModel = v }
            }
        }
    }
}

struct AccountsSettings: View {
    @Environment(AppModel.self) private var model
    @State private var codes: [String] = []

    var body: some View {
        let st = model.authState
        Sec("Sign In") {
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
        Sec("Passkeys") {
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
            Sec("Recovery Codes") {
                ForEach(codes, id: \.self) { Text($0).font(Theme.F.monoBody).textSelection(.enabled) }
            }
            .accessibilityIdentifier("recovery-codes")
        }
        Sec {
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
            Sec("Coordinator") { BriefPickers(s: s) }
                .task { await loadRules() }
            Sec("How You Approve") {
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
            Sec("Defaults by Environment") {
                ForEach(["dev", "staging", "prod"], id: \.self) { e in
                    Picker(Fmt.env(e), selection: Binding(get: { s.envDefaults[e] ?? "auto" }, set: { v in
                        save(model, s) { $0.envDefaults[e] = v }
                    })) {
                        ForEach(envModes, id: \.0) { Text($0.1).tag($0.0) }
                    }
                }
            }
            Sec("Messages from Threads") {
                ForEach(["dev", "staging", "prod"], id: \.self) { e in
                    Picker(Fmt.env(e), selection: Binding(get: { (s.envInbound[e] ?? "").isEmpty ? "accept" : s.envInbound[e]! },
                                                          set: { v in save(model, s) { $0.envInbound[e] = v } })) {
                        Text("Accept").tag("accept")
                        Text("Ask").tag("ask")
                        Text("Refuse").tag("refuse")
                    }
                    .accessibilityIdentifier("inbound-\(e)")
                }
            }
            if !rules.isEmpty {
                Sec("Standing Rules") {
                    ForEach(rules, id: \.id) { r in
                        HStack {
                            Text(r.pattern).font(Theme.F.monoBody)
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
                .region("rules")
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
