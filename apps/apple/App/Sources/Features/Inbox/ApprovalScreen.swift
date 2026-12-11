import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One step's page (design system 65): the head (avatar, project, thread, age), the ask in 28 or the amount in mono 44,
/// what it does, the command and facts in code blocks, Thread and Machine, then Deny and Approve at 50 pt, pinned to the
/// bottom on iPhone. Outside the Inbox it is a glass sheet.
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

    /// Code blocks and groups: one step up from the page, or from the sheet's own fill.
    private var fill: Color { inSheet ? Theme.bg3 : Theme.bg2 }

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

    private func codeBlock(_ lines: [Text]) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            ForEach(Array(lines.enumerated()), id: \.offset) { _, l in l }
        }
        .font(Theme.mono(13.5))
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(fill))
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
        let machineName = client.fleet().machines.first { $0.id == a.machine }?.name ?? a.machine
        let from = a.action == "schedule" ? (a.harness.isEmpty ? "Coordinator" : a.harness) : a.threadTitle
        let title = a.amount ?? (a.isMono && !a.consequence.isEmpty ? a.consequence : a.actionText)
        let what =
            a.isNode
            ? (a.write ? "Write" : "Read")
            : a.amount != nil ? (a.consequence.isEmpty ? a.detail : a.consequence) : a.isMono ? "" : a.consequence
        VStack(alignment: .leading, spacing: 0) {
            if inSheet { ConnectionCapsule().frame(maxWidth: .infinity).padding(.top, 14) }
            ItemHead(project: a.project, projectName: kind, from: from, createdMs: a.createdMs, title: title, amount: a.amount != nil)
                .padding(.top, wide ? 40 : 12)
            if !what.isEmpty {
                Text(what).font(.scaled(size: 17)).foregroundStyle(Theme.text2).padding(.top, 6)
            }
            if a.amount == nil, title != a.actionText {
                codeBlock([Text(a.actionText).foregroundStyle(Theme.text)])
                    .padding(.top, 16)
                    .accessibilityIdentifier("command")
            }
            if a.action == "pair", !a.fingerprint.isEmpty {
                codeBlock([Text(verbatim: "Fingerprint \(a.fingerprint)").foregroundStyle(Theme.text)])
                    .padding(.top, 16)
                    .accessibilityIdentifier("fingerprint")
                Text("Approve only if the computer you set up prints the same")
                    .font(.scaled(size: 15)).foregroundStyle(Theme.text2).padding(.top, 6)
                    .accessibilityIdentifier("fingerprint-hint")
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
            let machine = !a.machine.isEmpty && !a.thread.isEmpty
            if !a.thread.isEmpty || machine {
                Group2 {
                    if !a.thread.isEmpty {
                        Cell("Thread", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
                            .accessibilityIdentifier("approval-thread")
                    }
                    if machine {
                        if !a.thread.isEmpty { Sep() }
                        Cell("Machine", value: machineName)
                    }
                }
                .environment(\.groupFill, fill)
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
        ["schedule", "pair", "secret", "push_branch"].contains(a.action) || (a.isNode && a.write)
    }

    /// The quiet text button under Deny and Approve: Ask Why.
    @ViewBuilder
    private func quiet(_ a: ApprovalVm) -> some View {
        if a.status == "pending", !Held.shared.ids.contains(a.id), a.action != "peer_message" {
            HStack(spacing: 24) {
                if offerWhy(a) {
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
                        .buttonStyle(PillButtonStyle(kind: .destructive, large: true))
                        .frame(maxWidth: wide ? 140 : .infinity)
                        .accessibilityIdentifier("deny")
                    Button("Approve") { approve(a) }
                        .buttonStyle(.pillPrimaryLarge)
                        .frame(maxWidth: wide ? 240 : .infinity)
                        .keyboardShortcut(.return, modifiers: .command)
                        .accessibilityIdentifier("approve")
                }
                .frame(maxWidth: .infinity, alignment: wide ? .trailing : .center)
            }
        }
    }

    private func approve(_ a: ApprovalVm) {
        error = ""
        guard a.action == "pair" else {
            Decide.approve(a, model: model)
            done(a.id)
            return
        }
        // A new computer is approved with the passkey, and confirming is the confirmation: no undo hold.
        Task {
            guard let client = model.client else { return }
            let req = Params.approvalResolve(
                .with {
                    $0.id = a.id
                    $0.decision = "allow"
                    $0.scope = "once"
                })
            do {
                try await ApproveDraft.stepped(req, client: client, model: model)
                model.haptic(.success)
                model.show("Approved")
                done(a.id)
            } catch {
                self.error = error.localizedDescription
            }
        }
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
            ItemHead(
                project: a.project, projectName: a.projectName.isEmpty ? "Message" : a.projectName,
                from: "from \(a.fromTitle)", createdMs: a.createdMs, title: a.actionText
            )
            .padding(.top, wide ? 40 : 12)
            Text(a.detail)
                .font(Theme.F.body)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(fill))
                .textSelection(.enabled)
                .padding(.top, 16)
                .accessibilityIdentifier("message-text")
            Group2 {
                Cell("From", action: { nav.open(.thread(a.fromThread)) }) { Text(a.fromTitle) }
                Sep()
                Cell("To", action: { nav.open(.thread(a.thread)) }) { Text(a.threadTitle) }
            }
            .environment(\.groupFill, fill)
            .padding(.top, 18)
            if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).font(Theme.F.footnote).padding(.top, 12) }
        }
    }

    @ViewBuilder
    private func messageButtons(_ a: ApprovalVm) -> some View {
        VStack(spacing: 10) {
            GlassEffectContainer {
                Theme.pair {
                    Button("Deny") { decide(a, "deny", "once") }.buttonStyle(PillButtonStyle(kind: .destructive, large: true))
                        .accessibilityIdentifier("deny")
                    Button("Allow") { decide(a, "allow", "once") }.buttonStyle(.pillPrimaryLarge).accessibilityIdentifier("approve")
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
            Text("Sign in to \(Fmt.loginName(login.harness))\(login.machine == "coordinator" ? " for the coordinator" : "")")
                .font(Theme.F.heroWhat).padding(.top, 6)
            Text(login.code).font(Theme.mono(28, .semibold)).textSelection(.enabled).padding(.top, 10)
            Spacer().frame(height: 24)
            Button("Open") { if let u = URL(string: login.url) { openURL(u) } }
                .buttonStyle(.pillPrimaryLarge)
                .frame(maxWidth: Theme.mac ? 240 : .infinity)
                .accessibilityIdentifier("open-login")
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
