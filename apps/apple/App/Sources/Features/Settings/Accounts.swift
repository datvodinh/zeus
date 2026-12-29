import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct Accounts: View {
    @Environment(AppModel.self) private var model
    @State private var codes: [String] = []
    @State private var adding = false

    var body: some View {
        let me = model.authState
        Group {
            if Kit.wide {
                VStack(spacing: 4) {
                    Face(size: 64)
                    Text(me?.called ?? "").words(.name).foregroundStyle(Theme.text).lineLimit(1).accessibilityAddTraits(.isHeader)
                }
                .padding(.top, 4)
                .padding(.bottom, 8)
            }
            Rows {
                if let email = me?.email, !email.isEmpty { Cell("Email", value: email) }
                if let login = me?.github, !login.isEmpty {
                    Cell("GitHub", value: login)
                } else if me?.providers.github == true {
                    connect("github", "GitHub")
                }
                RepositoryAccess()
                if me?.providers.apple == true {
                    if me?.apple == true { Cell("Apple", value: "Connected") } else { connect("apple", "Apple") }
                }
            }
            Rows {
                Cell("Passkeys", value: "\(me?.passkeys ?? 0)").accessibilityElement(children: .combine).accessibilityIdentifier("passkeys")
                Cell("Add Passkey", action: add).disabled(adding).accessibilityIdentifier("add-passkey")
            }
            Rows {
                Cell("Server", value: model.broker?.place ?? "")
                Cell("Use Another Server") { model.forgetBroker() }.accessibilityIdentifier("another-broker")
            }
            if Kit.wide { SignOut() }
        }
        .keeps(Stores.credentials)
        .sheet(isPresented: Binding(get: { !codes.isEmpty }, set: { if !$0 { codes = [] } })) {
            CodesSheet(codes: codes) { codes = [] }
        }
    }

    private func connect(_ provider: String, _ name: String) -> some View {
        Cell(name) {
            Button("Connect") {
                Task {
                    do {
                        try await Passkeys.stepUp(model: model)
                        try await OAuth.signIn(provider, model: model, connect: true)
                        await model.refresh()
                    } catch {
                        tell(error)
                    }
                }
            }
            .buttonStyle(.quiet.small)
            .accessibilityLabel("Connect \(name)")
            .accessibilityIdentifier("connect-\(provider)")
        }
    }

    private func add() {
        adding = true
        Task {
            defer { adding = false }
            do {
                codes = try await Passkeys.register(model: model, setupToken: nil)
                await model.refresh()
            } catch {
                tell(error)
            }
        }
    }

    private func tell(_ error: any Error) {
        if !error.isCancel { model.show(error.localizedDescription) }
    }
}

private struct RepositoryAccess: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var asks = false
    private static let key = "github-access"

    var body: some View {
        if Stores.credentials.now?.contains(where: { $0.kind == "github_token" }) == true, !Later.shared.isOut(Self.key) {
            Cell("Repository access") {
                Button("Remove") { asks = true }.buttonStyle(.quiet.small).accessibilityIdentifier("github-remove-access")
            }
            .sheet(isPresented: $asks) {
                ConfirmSheet(
                    ask: "Remove repository access?",
                    words: "Agents can\u{2019}t push with your GitHub token until you sign in with GitHub again.",
                    act: "Remove", id: "confirm-github", actId: "confirm-github-yes", go: remove)
            }
        }
    }

    private func remove() {
        Later.shared.hold(Self.key, "Removed", model: model) { [client] in
            _ = try await client.send(
                .credentialRevoke(
                    .with {
                        $0.kind = "github_token"
                        $0.name = "github"
                        $0.delete = true
                    }))
            await Stores.credentials.load(client)
        }
    }
}

struct SignOut: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Rows {
            Cell("Sign Out", danger: true) { Task { await leave() } }.accessibilityIdentifier("sign-out")
        }
        .readies(nil, mood: .ready, size: SignInWindow.face, seat: .large)
    }

    private func leave() async {
        #if os(macOS)
            dismiss()
            nav.fronts?()
        #else
            if nav.account {
                nav.account = false
                try? await Task.sleep(for: .milliseconds(450))
            }
        #endif
        await nav.gate.leaves(model)
    }
}

extension URL {
    var place: String { (host() ?? "") + (port.map { ":\($0)" } ?? "") }
}
