import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI
#if os(iOS)
import UIKit
#endif

/// Signing in to one harness, the way its CLI does, in one 548 pt sheet whose steps change in place
/// (design system 35): how, then the code or page the CLI shows, a key, done, or no computer online.
struct SignInSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    let harness: String
    var method: String?

    enum Step: Equatable { case loading, pick, provider(String), running, key, done, offline, failed(String) }

    @State private var step = Step.loading
    @State private var chosen: LoginMethod?
    @State private var opened = false
    @State private var pasted = ""
    #if os(iOS)
    @State private var clipboard = false
    #else
    @State private var clipboard = true
    #endif
    @State private var busy = false
    @State private var now = Date()
    @FocusState private var typing: Bool

    private var id: String { SignIn.id(harness) }
    private var login: Login? { client.logins[harness] }
    private var live: Protocol_V1_LoginStep? { client.loginSteps[id] }

    var body: some View {
        VStack(spacing: 0) {
            header
            Text(command)
                .font(Theme.mono(15))
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
                .frame(height: 20)
                .padding(.top, -6)
                .accessibilityIdentifier("sign-in-command")
            VStack(spacing: 10) { content }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .animation(.easeInOut(duration: 0.2), value: step)
            statusLine
                .frame(height: 22)
                .padding(.bottom, 12)
            button
                .frame(height: 50)
        }
        .padding(.horizontal, 16)
        .padding(.top, 10)
        .padding(.bottom, 30)
        .ignoresSafeArea(.container, edges: .bottom)
        .presentationDetents([.height(548)])
        .presentationDragIndicator(.visible)
        .presentationBackground(.regularMaterial)
        .region("sign-in-sheet")
        .task { await begin() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .task(id: "tick") {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(1))
                now = Date()
            }
        }
        .onChange(of: live?.kind ?? "") { _, k in follow(k) }
        .onDisappear {
            if step == .running { Task { await client.cancelLogin(id) } }
        }
    }

    /// What the CLI runs at this step: the chosen way's command, the key's variable, or the CLI's sign-in command
    /// while you pick ("codex login", "opencode auth login").
    private var command: String {
        if let c = chosen, !c.command.isEmpty { return c.command }
        if chosen?.kind == "api_key" { return keyEnv }
        let base = login?.methods.first { !$0.command.isEmpty }?.command ?? ""
        return base.components(separatedBy: " --").first ?? base
    }

    private var keyEnv: String {
        ["anthropic": "ANTHROPIC_API_KEY", "openai": "OPENAI_API_KEY", "google": "GEMINI_API_KEY", "xai": "XAI_API_KEY"][chosen?.provider ?? ""]
            ?? "API key"
    }

    private var title: String {
        if chosen?.kind == "api_key" { return "Add \(articled(SignIn.providerName(chosen?.provider ?? ""))) API Key" }
        return "Sign In to \(Fmt.harness(harness))"
    }

    private func articled(_ w: String) -> String { "AEIOU".contains(w.prefix(1)) ? "an \(w)" : "a \(w)" }

    private var header: some View {
        HStack {
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityIdentifier("sign-in-close")
            Spacer()
            Text(title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
            Spacer()
            Color.clear.frame(width: 44, height: 44)
        }
        .padding(.top, 6)
    }

    @ViewBuilder
    private var content: some View {
        switch step {
        case .loading:
            ProgressView().tint(Theme.text2)
        case .pick:
            picker
        case .provider(let p):
            Well(padding: EdgeInsets(top: 8, leading: 8, bottom: 8, trailing: 8)) {
                VStack(spacing: 0) {
                    ForEach(providers(login?.methods ?? []).first { $0.id == p }?.methods ?? [], id: \.id) { m in
                        OptionRow(title: m.kind == "api_key" ? "API key" : m.label, detail: detail(m), recommended: m.kind == "subscription") { choose(m) }
                            .accessibilityIdentifier("sign-in-method")
                    }
                }
            }
        case .running:
            running
        case .key:
            Well(padding: EdgeInsets(top: 0, leading: 18, bottom: 0, trailing: 12)) {
                HStack(spacing: 12) {
                    ZStack(alignment: .leading) {
                        TextField("", text: $pasted, prompt: Text(keyHint).foregroundStyle(Theme.text3))
                            .font(Theme.mono(17))
                            .foregroundStyle(Theme.text)
                            .autocorrectionDisabled()
                            #if os(iOS)
                            .textInputAutocapitalization(.never)
                            #endif
                            .focused($typing)
                            .opacity(typing || pasted.isEmpty ? 1 : 0)
                            .accessibilityIdentifier("key-input")
                        if !typing, !pasted.isEmpty {
                            Text(verbatim: "\u{2022}\u{2022}\u{2022}\u{2022}\u{2022}\u{2022}" + String(pasted.suffix(4)))
                                .font(Theme.mono(17))
                                .foregroundStyle(Theme.text)
                                .lineLimit(1)
                                .allowsHitTesting(false)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    pasteButton
                }
                .frame(minHeight: 68)
            }
            .region("key-field")
        case .done:
            VStack(spacing: 12) {
                Mochi(state: .hello, size: 150, entrance: true)
                Text(login.map { $0.kind == "api_key" ? "Key saved" : "Signed in to \(SignIn.plan($0))" } ?? "Signed in")
                    .font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                    .accessibilityIdentifier("signed-in-title")
                Label("Works on every computer", systemImage: "checkmark")
                    .font(.scaled(size: 17)).foregroundStyle(Theme.text2)
            }
        case .offline:
            VStack(spacing: 12) {
                Mochi(state: .offline, size: 150)
                Text("No computer is online").font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                    .accessibilityIdentifier("sign-in-offline")
            }
        case .failed(let why):
            VStack(spacing: 12) {
                Mochi(state: .error, size: 150)
                Text("The sign-in didn\u{2019}t finish").font(.scaled(size: 24, weight: .semibold)).foregroundStyle(Theme.text)
                Text(why).font(.scaled(size: 16)).foregroundStyle(Theme.text2).multilineTextAlignment(.center).lineLimit(2)
            }
            .accessibilityIdentifier("sign-in-failed")
        }
    }

    private var keyHint: String {
        if chosen?.kind == "token" { return "sk-ant-oat01-\u{2026}" }
        return ["anthropic": "sk-ant-\u{2026}", "openai": "sk-\u{2026}", "google": "AIza\u{2026}", "xai": "xai-\u{2026}"][chosen?.provider ?? ""] ?? "Paste the key"
    }

    /// The system paste control, so reading the clipboard asks nothing. The system greys it out while the clipboard
    /// holds no text; Paste stays at full strength then, and on the key step it opens the field for typing.
    @ViewBuilder
    private var pasteButton: some View {
        Group {
            if clipboard {
                PasteButton(payloadType: String.self) { got in
                    if let s = got.first { Task { @MainActor in pasted = s.trimmingCharacters(in: .whitespacesAndNewlines); typing = false } }
                }
                .labelStyle(.titleOnly)
            } else {
                Button("Paste") { if step == .key { typing = true } }
                    .buttonStyle(.borderedProminent)
                    .foregroundStyle(Theme.text)
            }
        }
        .buttonBorderShape(.capsule)
        .tint(Theme.fill)
        .accessibilityIdentifier("paste")
        #if os(iOS)
        .onAppear { clipboard = UIPasteboard.general.hasStrings }
        .onReceive(NotificationCenter.default.publisher(for: UIPasteboard.changedNotification)) { _ in
            clipboard = UIPasteboard.general.hasStrings
        }
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.willEnterForegroundNotification)) { _ in
            clipboard = UIPasteboard.general.hasStrings
        }
        #endif
    }

    @ViewBuilder
    private var picker: some View {
        let methods = login?.methods ?? []
        if harness == "opencode" {
            Group2 {
                ForEach(Array(providers(methods).enumerated()), id: \.element.id) { i, p in
                    if i > 0 { Sep() }
                    let sub = p.methods.first { $0.kind == "subscription" }
                    let using = sub != nil && SignIn.signedIn(login) && login?.kind == "subscription"
                    Cell(SignIn.providerName(p.id),
                         sub: using ? SignIn.plan(login!) : sub.map { "\($0.label) or API key" } ?? "API key",
                         action: { if p.methods.count > 1 { step = .provider(p.id) } else if let m = p.methods.first { choose(m) } }) {
                        if using { SignedInMark() }
                    }
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("sign-in-method")
                }
            }
            .environment(\.groupFill, Color.white.opacity(0.07))
        } else {
            Well(padding: EdgeInsets(top: 8, leading: 8, bottom: 8, trailing: 8)) {
                VStack(spacing: 0) {
                    ForEach(Array(methods.enumerated()), id: \.element.id) { i, m in
                        OptionRow(title: m.label, detail: detail(m), recommended: i == 0 && m.kind == "subscription") { choose(m) }
                            .accessibilityIdentifier("sign-in-method")
                    }
                }
            }
        }
    }

    private struct Provider {
        let id: String
        let methods: [LoginMethod]
    }

    /// OpenCode's ways in, one row per provider: OpenAI's ChatGPT sign-in and its key share a row.
    private func providers(_ ms: [LoginMethod]) -> [Provider] {
        var order: [String] = []
        var by: [String: [LoginMethod]] = [:]
        for m in ms {
            let p = m.provider.isEmpty ? "openai" : m.provider
            if by[p] == nil { order.append(p) }
            by[p, default: []].append(m)
        }
        return order.map { Provider(id: $0, methods: by[$0] ?? []) }
    }

    private func detail(_ m: LoginMethod) -> String {
        switch m.kind {
        case "subscription": return harness == "claude-code" ? "Pro, Max, Team or Enterprise." : "Your \(SignIn.vendor(harness)) plan."
        case "token": return "One you made with claude setup-token."
        default: return "Billed per use by \(SignIn.providerName(m.provider))."
        }
    }

    @ViewBuilder
    private var running: some View {
        if let s = live, s.kind == "confirm_code" {
            Well(padding: EdgeInsets(top: 20, leading: 16, bottom: 18, trailing: 16)) {
                VStack(spacing: 0) {
                    Text("Confirm this code at").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                    Text(host(s.url)).font(.scaled(size: 16)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(s.code)
                        .font(Theme.mono(40, .medium))
                        .tracking(1.2)
                        .foregroundStyle(Theme.text)
                        .frame(height: 54)
                        .padding(.top, 10)
                        .textSelection(.enabled)
                        .accessibilityIdentifier("sign-in-code")
                    if s.expiresMs > 0 {
                        Text("Expires in \(Text(verbatim: left(s.expiresMs)).font(Theme.mono(16)))")
                            .font(.scaled(size: 16))
                            .foregroundStyle(Theme.text2)
                            .contentTransition(.numericText())
                            .padding(.top, 6)
                    }
                }
                .multilineTextAlignment(.center)
            }
        } else if let s = live, s.kind == "open_url" || s.kind == "paste_code" {
            numbered(1, "Approve on \(host(s.url))", later: false) {
                Button("Open") { if let u = URL(string: s.url) { openURL(u); opened = true } }
                    .buttonStyle(.pillPrimary)
                    .accessibilityIdentifier("open-sign-in-page")
            }
            numbered(2, pasted.isEmpty ? "Paste the code" : "Code pasted", later: !opened && pasted.isEmpty) {
                pasteButton
            }
        } else {
            ProgressView().tint(Theme.text2)
        }
    }

    private func numbered(_ n: Int, _ label: String, later: Bool, @ViewBuilder right: () -> some View) -> some View {
        Well(padding: EdgeInsets(top: 0, leading: 16, bottom: 0, trailing: 12)) {
            HStack(spacing: 12) {
                Text("\(n)").font(Theme.mono(14)).foregroundStyle(Theme.text)
                    .frame(width: 26, height: 26)
                    .background(Circle().fill(Color.white.opacity(0.12)))
                Text(label).font(.scaled(size: 19)).foregroundStyle(later ? Theme.text2 : Theme.text)
                    .lineLimit(1)
                    .minimumScaleFactor(0.85)
                    .frame(maxWidth: .infinity, alignment: .leading)
                right()
            }
            .frame(minHeight: 68)
        }
    }

    @ViewBuilder
    private var statusLine: some View {
        if step == .running, live?.kind == "confirm_code", opened {
            HStack(spacing: 8) {
                PulseDot()
                Text("Waiting for \(SignIn.vendor(harness))")
            }
            .font(.scaled(size: 16)).foregroundStyle(Theme.text2)
            .accessibilityIdentifier("sign-in-waiting")
        } else {
            Color.clear
        }
    }

    @ViewBuilder
    private var button: some View {
        switch step {
        case .running where live?.kind == "confirm_code":
            Button(opened ? "Open Again" : "Copy Code and Open") {
                #if os(iOS)
                UIPasteboard.general.string = live?.code
                #endif
                if let u = URL(string: live?.url ?? "") { openURL(u) }
                opened = true
            }
            .buttonStyle(.pillPrimaryLarge)
            .accessibilityIdentifier("copy-and-open")
        case .running where live?.kind == "open_url" || live?.kind == "paste_code":
            Button("Continue") { submit(method: "") }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(pasted.isEmpty || busy)
                .accessibilityIdentifier("sign-in-continue")
        case .key:
            Button("Save") { submit(method: chosen?.id ?? "") }
                .buttonStyle(.pillPrimaryLarge)
                .disabled(pasted.isEmpty || busy)
                .accessibilityIdentifier("sign-in-save")
        case .done:
            Button("Done") { dismiss() }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("sign-in-done")
        case .offline, .failed:
            Button("Try Again") { Task { await begin() } }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("sign-in-retry")
        default:
            Color.clear
        }
    }

    private func host(_ url: String) -> String {
        URL(string: url)?.host() ?? url
    }

    private func left(_ ms: Int64) -> String {
        let s = max(0, Int(Double(ms) / 1000 - now.timeIntervalSince1970))
        return String(format: "%d:%02d", s / 60, s % 60)
    }

    private func begin() async {
        step = .loading
        opened = false
        pasted = ""
        let ls = (try? await client.loadLogins()) ?? []
        let methods = ls.first { $0.harness == harness }?.methods ?? []
        if let method, let m = methods.first(where: { $0.id == method }) {
            choose(m)
        } else if methods.count == 1, let m = methods.first {
            choose(m)
        } else {
            chosen = nil
            step = .pick
        }
    }

    private func choose(_ m: LoginMethod) {
        chosen = m
        pasted = ""
        if m.kind == "api_key" || m.kind == "token" {
            step = .key
            return
        }
        step = .running
        Task {
            do {
                _ = try await client.startLogin(harness, method: m.id)
            } catch let e as BrokerError where e.code == "unavailable" {
                step = .offline
            } catch {
                step = .failed(error.localizedDescription)
            }
        }
    }

    private func follow(_ kind: String) {
        guard step == .running else { return }
        switch kind {
        case "done":
            step = .done
            model.haptic(.success)
        case "failed":
            step = .failed(live?.error.isEmpty == false ? live!.error : "Try again.")
        default:
            break
        }
    }

    private func submit(method: String) {
        busy = true
        Task {
            defer { busy = false }
            do {
                _ = try await client.answerLogin(id, code: pasted, method: method)
                if !method.isEmpty {
                    _ = try? await client.loadLogins()
                    step = .done
                    model.haptic(.success)
                }
            } catch {
                step = .failed(error.localizedDescription)
            }
        }
    }
}

/// How an ended sign-in reaches you: a question panel with one action row that opens the sign-in sheet
/// (design system 37). Inside a sheet it takes the well's fills.
struct SignInPanel: View {
    @Environment(Client.self) private var client
    let harness: String
    var waiting = 0
    var inSheet = false
    @State private var open = false

    var body: some View {
        let done = SignIn.signedIn(client.logins[harness])
        VStack(alignment: .leading, spacing: 0) {
            Text("\(Fmt.harness(harness)) needs you to sign in to \(SignIn.vendor(harness)) again.")
                .font(.scaled(size: 19)).foregroundStyle(Theme.text2)
                .padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 10)
            if done {
                Label("Signed in", systemImage: "checkmark")
                    .font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                    .frame(height: 52).padding(.horizontal, 16).padding(.bottom, 17)
                    .accessibilityIdentifier("sign-in-panel-done")
            } else {
                OptionRow(title: "Sign In",
                          detail: waiting > 1 ? "Then the \(waiting) threads continue." : "This thread continues by itself.",
                          chevron: true, fill: inSheet ? Color.white.opacity(0.12) : Theme.bg3) { open = true }
                    .accessibilityIdentifier("sign-in-panel-action")
            }
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(inSheet ? Color.white.opacity(0.07) : Theme.bg2))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("sign-in-panel")
        .sheet(isPresented: $open) { SignInSheet(harness: harness) }
        .task { if client.logins[harness] == nil { _ = try? await client.loadLogins() } }
    }
}
