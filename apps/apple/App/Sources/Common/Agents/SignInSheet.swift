import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct SignInSheet: View {
    private static let commands = ["claude-code": "claude", "codex": "codex login", "opencode": "opencode auth login", "grok-build": "grok login"]
    private static let keys = ["gemini-cli": "GEMINI_API_KEY", "computer-use": "ANTHROPIC_API_KEY"]

    static func signsIn(_ harness: String) -> Bool { commands[harness] != nil || keys[harness] != nil }

    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    let harness: String
    let machine: String
    @State private var shown: LoginVm?
    @State private var opened = ""
    @State private var refused = ""

    var body: some View {
        let there = client.info(machine)
        let name = there?.name ?? "your machine"
        let sign = there?.signIn(harness)
        let card = client.inbox().logins.first { $0.machine == machine && $0.harness == harness && !$0.code.isEmpty }
        let now = SignInNow(
            starts: sign?.starts == true, signed: sign?.state == "yes", code: card?.code ?? "", shown: shown?.code ?? "", refused: refused)
        let waiting = now.step == .code ? "Waiting for \(Fmt.loginSite(harness))" : "Getting a code from \(name)"
        SheetPage(
            "Sign In to \(Fmt.harness(harness))", done: now.step == .command ? "Done" : nil, closes: now.step != .done,
            aside: Kit.wide && now.step.waits ? AnyView(WaitLine(waiting)) : nil
        ) {
            switch now.step {
            case .command: command(on: name)
            case .asking, .code: SignInCode(login: card ?? shown)
            case .done: PairSays(mood: .done, title: Fmt.signedIn(harness, plan: sign?.plan ?? ""), text: "On \(name)").region("sign-in-done")
            }
        } foot: {
            if !Kit.wide, now.step.waits { WaitLine(waiting) }
            foot(now.step, card ?? shown)
        }
        .animation(.settle, value: now.step)
        .region("sign-in-sheet")
        .onChange(of: card, initial: true) { if let card { shown = card } }
        .task { await client.watchingWorkers() }
        .task(id: now.asks) { if now.asks { await ask() } }
    }

    @ViewBuilder private func command(on name: String) -> some View {
        let command = Self.commands[harness]
        Refused(refused)
        Lead("\(command == nil ? "Set this where the daemon of \(name) runs." : "Run this on \(name).") It shows here within a minute.")
        CommandBox(text: command ?? "\(Self.keys[harness] ?? "")=", copies: true, id: "sign-in-command")
    }

    @ViewBuilder private func foot(_ step: SignInStep, _ login: LoginVm?) -> some View {
        switch step {
        case .command:
            if !refused.isEmpty {
                Button("Try Again") { refused = "" }.buttonStyle(.main.wide).accessibilityIdentifier("sign-in-again")
            }
        case .asking, .code:
            Button(login != nil && login?.code == opened ? "Open Again" : "Copy Code and Open") {
                if let login { open(login) }
            }
            .buttonStyle(.main.wide)
            .disabled(login == nil)
            .accessibilityIdentifier("sign-in-open")
        case .done:
            Button("Done") { dismiss() }.buttonStyle(.main.wide).accessibilityIdentifier("sign-in-finished")
        }
    }

    private func open(_ login: LoginVm) {
        Clipboard.copy(login.code)
        opened = login.code
        if let url = URL(string: login.url) { openURL(url) }
    }

    private func ask() async {
        if shown != nil { try? await Task.sleep(for: .seconds(6)) }
        while !Task.isCancelled {
            do {
                try await client.send(
                    .signInStart(
                        .with {
                            $0.machine = machine
                            $0.harness = harness
                        }))
            } catch {
                if !Task.isCancelled { refused = error.localizedDescription }
                return
            }
            try? await Task.sleep(for: .seconds(4))
        }
    }
}
