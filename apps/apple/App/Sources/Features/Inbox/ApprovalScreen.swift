import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One approval. On iPhone it is a glass sheet: the label line (environment and when it expires), the amount (mono
/// 44) or the action, what it does, the command or facts in a code block, Thread and Machine, then Deny and Approve at
/// 50 pt. Production adds Face ID to Approve.
struct ApprovalScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.inSheet) private var inSheet
    let id: String
    var onDone: ((String) -> Void)?
    /// In a sheet: the height the content needs, so the sheet fits it.
    var onHeight: ((CGFloat) -> Void)?
    @State private var error = ""
    @State private var contentHeight: CGFloat = 0
    @State private var barHeight: CGFloat = 0

    /// iPad and Mac: the buttons sit under the detail in one row; iPhone pins them to the bottom.
    private var wide: Bool { Theme.mac || !nav.compact }

    var body: some View {
        let inbox = client.inbox()
        let settled = Held.shared.settled[id]?.approval
        Group {
            if let a = inbox.pending.first(where: { $0.id == id }) ?? settled ?? inbox.decided.first(where: { $0.id == id }) {
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        if a.action == "peer_message" { message(a) } else { detail(a) }
                        if wide { bar(a).offlineDimmed().padding(.top, 20) }
                    }
                    .frame(maxWidth: wide ? 520 : .infinity, alignment: .leading)
                    .padding(.horizontal, wide ? 0 : 20)
                    .frame(maxWidth: .infinity)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        contentHeight = $0
                        fit()
                    }
                }
                .scrollContentBackground(.hidden)
                .scrollBounceBehavior(.basedOnSize)
                .safeAreaBar(edge: .bottom, spacing: 0) {
                    if !wide {
                        VStack(spacing: 14) {
                            bar(a).offlineDimmed()
                            quiet(a)
                        }
                        .padding(.horizontal, 20)
                        .padding(.bottom, 12)
                        .padding(.top, inSheet ? 22 : 8)
                        .onGeometryChange(for: CGFloat.self) {
                            $0.size.height
                        } action: {
                            barHeight = $0
                            fit()
                        }
                    }
                }
            } else if let l = inbox.logins.first(where: { $0.id == id }) {
                LoginDetail(login: l)
            } else {
                EmptyState(title: inbox.loaded ? "This was decided" : "")
            }
        }
        .background((inSheet ? Color.clear : Theme.bg).ignoresSafeArea())
        .inlineTitle()
        .connectionCapsule(!inSheet && !nav.compact)
        .region("approval-detail")
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }

    private func fit() {
        if contentHeight > 0, barHeight > 0 { onHeight?(contentHeight + barHeight) }
    }

    private func done(_ aid: String) {
        if let onDone { onDone(aid) } else if nav.compact { nav.back() }
    }

    /// The label line: the environment and the project (or what kind of ask), and the time it expires in mono.
    private func labelLine(_ text: String, _ a: ApprovalVm) -> some View {
        HStack(spacing: 6) {
            Text(text).lineLimit(1)
            Spacer(minLength: 8)
            if a.expiresMs > 0, a.status == "pending" {
                Text("Expires \(Text(Fmt.clock(a.expiresMs)).font(Theme.mono(13.5, .medium)))")
            }
        }
        .font(.scaled(size: 13.5, weight: .semibold))
        .foregroundStyle(Theme.text2)
        .accessibilityIdentifier("approval-label")
    }

    private func codeBlock(_ lines: [Text]) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            ForEach(Array(lines.enumerated()), id: \.offset) { _, l in l }
        }
        .font(Theme.mono(13.5))
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.bg3))
        .textSelection(.enabled)
    }

    @ViewBuilder
    private func detail(_ a: ApprovalVm) -> some View {
        let kind =
            a.action == "schedule"
            ? "New schedule"
            : a.isNode
                ? a.nodeName
                : a.action == "pair"
                    ? "New machine"
                    : a.projectName.isEmpty ? "Approval" : a.projectName
        let label = "\(a.env == "prod" ? "Production" : Fmt.env(a.env.isEmpty ? "dev" : a.env)) \u{00B7} \(kind)"
        let machineName = client.fleet().machines.first { $0.id == a.machine }?.name ?? a.machine
        let what = a.isNode ? (a.write ? "Write" : "Read") : (a.amount != nil ? a.actionText : a.consequence)
        VStack(alignment: .leading, spacing: 0) {
            if inSheet { ConnectionCapsule().frame(maxWidth: .infinity).padding(.top, 14) }
            labelLine(label, a).padding(.top, wide ? 40 : 18)
            if let amount = a.amount {
                Text(amount)
                    .font(Theme.F.amount)
                    .tracking(-2.2)
                    .monospacedDigit()
                    .padding(.top, 10)
                    .accessibilityIdentifier("approval-action")
            } else if !a.isMono {
                Text(a.actionText)
                    .font(.scaled(size: 28, weight: .semibold))
                    .textSelection(.enabled)
                    .padding(.top, 10)
                    .accessibilityIdentifier("approval-action")
            }
            if !what.isEmpty, a.amount != nil || !a.isMono {
                Text(what).font(.scaled(size: 17)).foregroundStyle(Theme.text2).padding(.top, 6)
            }
            if a.isMono, a.amount == nil {
                if !a.consequence.isEmpty {
                    Text(a.consequence).font(.scaled(size: 28, weight: .semibold)).padding(.top, 10)
                }
                codeBlock([Text(a.actionText).foregroundStyle(Theme.text)])
                    .padding(.top, 14)
                    .accessibilityIdentifier("approval-action")
            }
            let facts = a.factLines
            if !facts.isEmpty {
                let w = max(8, (facts.map(\.key.count).max() ?? 0) + 2)
                codeBlock(
                    facts.map { f in
                        let key = Text(verbatim: f.key.padding(toLength: w, withPad: " ", startingAt: 0)).foregroundStyle(Theme.text2)
                        return Text("\(key)\(Text(verbatim: f.value).foregroundStyle(Theme.text))")
                    }
                )
                .padding(.top, 14)
                .accessibilityIdentifier("facts")
            }
            if !a.thread.isEmpty || !a.machine.isEmpty {
                Group2 {
                    if !a.thread.isEmpty {
                        Cell("Thread", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
                            .accessibilityIdentifier("approval-thread")
                    }
                    if !a.machine.isEmpty {
                        if !a.thread.isEmpty { Sep() }
                        Cell("Machine", value: machineName)
                    }
                }
                .environment(\.groupFill, Theme.bg3)
                .padding(.top, 18)
            }
            if !error.isEmpty {
                Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12)
                    .accessibilityIdentifier("approve-error")
            }
            if wide { quiet(a).padding(.top, 18) }
        }
    }

    private func offerWhy(_ a: ApprovalVm) -> Bool {
        a.env == "prod" || ["schedule", "pair", "secret", "push_branch"].contains(a.action) || (a.isNode && a.write)
    }

    /// The quiet text button under Deny and Approve: Ask Why.
    @ViewBuilder
    private func quiet(_ a: ApprovalVm) -> some View {
        if a.status == "pending", !Held.shared.ids.contains(a.id), a.action != "peer_message" {
            HStack(spacing: 24) {
                if offerWhy(a), a.env != "prod" {
                    Button("Ask Why") { Task { await askWhy(a) } }.accessibilityIdentifier("ask-why")
                }
            }
            .font(.scaled(size: 15, weight: .medium))
            .foregroundStyle(Theme.text2)
            .buttonStyle(.plain)
            .frame(maxWidth: .infinity)
            .frame(minHeight: 44)
        }
    }

    /// Deny and Approve, 50 pt, side by side; once decided, the result line in their place.
    @ViewBuilder
    private func bar(_ a: ApprovalVm) -> some View {
        let held = Held.shared.ids.contains(a.id)
        if a.status != "pending" || held || Held.shared.settled[a.id] != nil {
            HStack(spacing: 8) {
                Image(systemName: a.status == "denied" || Held.shared.settled[a.id]?.word == "Denied" ? "xmark" : "checkmark")
                Text(
                    held
                        ? "Approved"
                        : a.status == "allowed"
                            ? "Approved\(a.decidedBy.isEmpty ? "" : " by \(a.decidedBy)")"
                            : a.status == "denied" || Held.shared.settled[a.id]?.word == "Denied" ? "Denied" : "Expired")
            }
            .font(Theme.F.name)
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity)
            .frame(height: 50)
            .accessibilityIdentifier("decided")
        } else if a.action == "peer_message" {
            messageButtons(a)
        } else {
            GlassEffectContainer {
                Theme.pair {
                    Button("Deny") { Task { await deny(a) } }
                        .buttonStyle(.pillLarge)
                        .frame(maxWidth: wide ? 140 : .infinity)
                        .accessibilityIdentifier("deny")
                    Button {
                        Task { await approve(a) }
                    } label: {
                        HStack(spacing: 7) {
                            if Decide.faceID(a, model: model) { Image(systemName: "faceid") }
                            Text("Approve")
                        }
                    }
                    .buttonStyle(.approveLarge)
                    .frame(maxWidth: wide ? 240 : .infinity)
                    .keyboardShortcut(.return, modifiers: .command)
                    .accessibilityIdentifier("approve")
                }
                .frame(maxWidth: .infinity, alignment: wide ? .trailing : .center)
            }
        }
    }

    private func approve(_ a: ApprovalVm) async {
        error = ""
        if let e = await Decide.approve(a, model: model) {
            error = e
            return
        }
        done(a.id)
    }

    private func deny(_ a: ApprovalVm) async {
        if await Decide.deny(a, model: model) {
            model.show("Denied")
            done(a.id)
        }
    }

    private func askWhy(_ a: ApprovalVm) async {
        let text = "Why do you need this: \(a.actionText)?"
        if !a.thread.isEmpty {
            if await model.run(
                .threadSend(
                    .with {
                        $0.thread = a.thread
                        $0.text = text
                    })) != nil
            {
                nav.open(.thread(a.thread))
            }
        } else if !a.project.isEmpty {
            if await model.run(
                .chatSend(
                    .with {
                        $0.project = a.project
                        $0.text = text
                    })) != nil
            {
                nav.select(.chat(a.project))
            }
        }
    }

    @ViewBuilder
    private func message(_ a: ApprovalVm) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("Message \u{00B7} from \(a.fromTitle)").lineLimit(1)
                Spacer(minLength: 8)
                Text(Fmt.age(a.createdMs)).monospacedDigit()
            }
            .font(.scaled(size: 14, weight: .semibold))
            .foregroundStyle(Theme.text2)
            .padding(.top, wide ? 40 : 18)
            Text(a.actionText)
                .font(.scaled(size: 24, weight: .semibold))
                .padding(.top, 10)
                .accessibilityIdentifier("approval-action")
            Text(a.consequence).font(Theme.F.body).foregroundStyle(Theme.text2).padding(.top, 6)
            Text(a.detail)
                .font(Theme.F.body)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
                .background(RoundedRectangle(cornerRadius: Theme.R.inner, style: .continuous).fill(Theme.bg3))
                .textSelection(.enabled)
                .padding(.top, 14)
                .accessibilityIdentifier("message-text")
            Group2 {
                Cell("From", action: { nav.open(.thread(a.fromThread)) }) { Text(a.fromTitle) }
                Sep()
                Cell("To", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
            }
            .environment(\.groupFill, Theme.bg3)
            .padding(.top, 18)
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12) }
        }
    }

    @ViewBuilder
    private func messageButtons(_ a: ApprovalVm) -> some View {
        VStack(spacing: 10) {
            GlassEffectContainer {
                Theme.pair {
                    Button("Deny") { decide(a, "deny", "once") }.buttonStyle(.pillLarge).accessibilityIdentifier("deny")
                    Button("Allow") { decide(a, "allow", "once") }.buttonStyle(.approveLarge).accessibilityIdentifier("approve")
                }
            }
            Button("Allow This Conversation") { decide(a, "allow", "conversation") }
                .font(.scaled(size: 15, weight: .medium))
                .foregroundStyle(Theme.text2)
                .buttonStyle(.plain)
                .frame(minHeight: 44)
                .accessibilityIdentifier("allow-conversation")
        }
    }

    private func decide(_ a: ApprovalVm, _ decision: String, _ scope: String) {
        Task {
            guard let client = model.client else { return }
            do {
                try await client.send(
                    .approvalResolve(
                        .with {
                            $0.id = a.id
                            $0.decision = decision
                            $0.scope = scope
                        }))
                model.show(decision == "deny" ? "Denied" : "Allowed")
                done(a.id)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

struct LoginDetail: View {
    @Environment(\.openURL) private var openURL
    let login: LoginVm

    var body: some View {
        VStack(spacing: 6) {
            Text(login.machineName).font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text2)
            Text("Sign in to \(Fmt.loginName(login.harness))\(login.paste ? " for every machine" : "")").font(Theme.F.heroWhat).padding(.top, 6)
            if login.paste {
                Text("Open the page, then paste the code it shows").font(Theme.F.sub).foregroundStyle(Theme.text2).padding(.top, 10)
            } else {
                Text(login.code).font(Theme.mono(28, .semibold)).textSelection(.enabled).padding(.top, 10)
            }
            Spacer().frame(height: 24)
            Button("Open") { if let u = URL(string: login.url) { openURL(u) } }
                .buttonStyle(.pillPrimaryLarge)
                .frame(maxWidth: Theme.mac ? 240 : .infinity)
                .accessibilityIdentifier("open-login")
            if login.paste {
                PasteCodeField(id: login.id).padding(.top, 16)
            }
        }
        .padding(.horizontal, Theme.S.ctaSide)
        .padding(.top, Theme.mac ? 64 : 40)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
    }
}

/// iPhone: an approval as a glass sheet with its grabber, over whatever you were on.
struct ApprovalSheet: View {
    @Environment(\.dismiss) private var dismiss
    let id: String
    @State private var height: CGFloat = 0

    var body: some View {
        NavigationStack {
            ApprovalScreen(id: id, onDone: { _ in dismiss() }, onHeight: { h in height = ceil(h) })
                #if os(iOS)
                    .toolbar(.hidden, for: .navigationBar)
                #endif
        }
        .environment(\.inSheet, true)
        .presentationDetents(height > 0 ? [.height(height)] : [.medium])
        .presentationBackground(Theme.bg2)
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(Theme.R.sheet)
    }
}

/// The code a sign-in page showed, pasted back into that sign-in (Claude's one-time setup).
struct PasteCodeField: View {
    @Environment(Client.self) private var client
    let id: String
    @State private var code = ""
    @State private var busy = false
    @State private var err = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 8) {
                TextField("", text: $code, prompt: Text("Paste the code").foregroundStyle(Theme.text3))
                    .font(Theme.F.monoBody)
                    #if os(iOS)
                        .textInputAutocapitalization(.never)
                    #endif
                    .autocorrectionDisabled()
                    .padding(.horizontal, 12)
                    .frame(height: 40)
                    .background(Theme.field, in: .capsule)
                    .accessibilityIdentifier("login-code")
                Button {
                    Task { await send() }
                } label: {
                    if busy { Dots(size: 5, ink: Theme.text) } else { Text("Connect") }
                }
                .buttonStyle(.pillPrimary)
                .disabled(busy || code.trimmingCharacters(in: .whitespaces).isEmpty)
                .accessibilityIdentifier("login-connect")
            }
            if !err.isEmpty { Text(err).font(Theme.F.inboxMeta).foregroundStyle(Theme.danger) }
        }
    }

    private func send() async {
        busy = true
        defer { busy = false }
        do {
            try await client.send(
                .loginCode(
                    .with {
                        $0.id = id
                        $0.code = code.trimmingCharacters(in: .whitespacesAndNewlines)
                    }))
            code = ""
            err = ""
        } catch {
            err = error.localizedDescription
        }
    }
}
