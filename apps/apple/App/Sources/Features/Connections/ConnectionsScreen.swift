import ClientKit
import DesignSystem
import SwiftUI

/// Connections, one list: each row the outside system, what it is for and where it is allowed; a row pushes its page.
/// The GitHub token is not listed: it sits with the GitHub sign-in in Settings > Accounts.
struct ConnectionsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var conns: [Credential] = []
    @State private var loaded = false
    @State private var failed: String?
    @State private var add = false

    var body: some View {
        let failure = failed.map { cause in
            Connectivity.shared.pathOK
                ? LoadFailure(title: "Couldn\u{2019}t load Connections", cause: cause) { await reload() }
                : LoadFailure(title: "You\u{2019}re offline", cause: "", retry: { await reload() }, offline: true)
        }
        Loading(ready: loaded, failed: loaded ? nil : failure) {
            if conns.isEmpty {
                StateView(
                    scene: .credentials, title: "No connections yet", line: ConnectionWords.empty, button: "Add Connection",
                    buttonID: "add-credential"
                ) { add = true }
            } else if nav.desk {
                ConnectionList(conns: conns) { await reload() }
            } else {
                content
            }
        } skeleton: {
            CellsSkeleton(groups: [3])
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle("Connections")
        .inlineTitle()
        .connectionCapsule()
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    add = true
                } label: {
                    Label("Add Connection", systemImage: "plus")
                }
                .accessibilityIdentifier("add-credential")
            }
        }
        .sheet(isPresented: $add) {
            AddConnectionSheet { k in
                add = false
                Task {
                    await reload()
                    nav.open(.credential(k))
                }
            }
        }
        .task { await reload() }
    }

    private var content: some View {
        List {
            Sec {
                ForEach(conns, id: \.key) { c in
                    row(c).tag(c.key)
                }
            }
        }
        .boardForm()
        .accessibilityIdentifier("credential-list")
        .frame(maxWidth: .infinity)
        .refreshable { await reload() }
    }

    @ViewBuilder
    private func row(_ c: Credential) -> some View {
        let about = ConnectionWords.firstLine(c.description_p)
        let label = HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 2) {
                Text(c.name).font(Theme.mono(17)).lineLimit(1)
                if !about.isEmpty {
                    Text(about).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
                }
                Text(c.allowedWords).font(Theme.F.status).foregroundStyle(Theme.text2).lineLimit(1)
            }
            Spacer(minLength: 4)
            Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
        }
        .padding(.vertical, Theme.mac ? 4 : 6)
        .accessibilityIdentifier("credential-row")
        Button {
            nav.open(.credential(c.key))
        } label: {
            label.frame(maxWidth: .infinity, alignment: .leading).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.text)
    }

    private func reload() async {
        if model.debugState == "cold" { return }
        if model.debugState == "slow", !loaded { try? await Task.sleep(for: AppModel.slow) }
        if model.debugState == "error" {
            failed = "The server isn\u{2019}t responding."
            return
        }
        do {
            let all = try await client.call(.credentialList(.init()), { if case .credentials(let x) = $0 { x } else { nil } }).credentials
            conns = all.filter { ConnectionWords.listed(kind: $0.kind) }
            loaded = true
            failed = nil
        } catch {
            if !loaded { failed = AppModel.cause(error) }
        }
    }
}
