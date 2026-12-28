import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Checkouts: View {
    let machine: Protocol_V1_Machine
    let set: (Protocol_V1_MachineSettings) -> Void
    @State private var adding = false

    var body: some View {
        let s = machine.settings
        let held = s.applied.checkouts.checkouts
        if s.applied.hasCheckouts {
            if s.locked || s.local.contains("checkouts") {
                Rows("Code folders", note: held.isEmpty ? "" : "Set on the machine itself.") {
                    ForEach(held, id: \.path) { CheckoutRow(path: $0.path, repo: $0.repo) }
                }
                .region("machine-checkouts")
            } else {
                Rows("Code folders") {
                    ForEach(paths, id: \.self) { path in
                        CheckoutRow(
                            path: path, repo: held.first { $0.path == path }?.repo ?? "", why: s.errors["checkouts:\(path)"] ?? "",
                            online: machine.online
                        ) {
                            set(.checkouts(paths.filter { $0 != path }))
                        }
                    }
                    Cell("Add a Folder") { adding = true }.accessibilityIdentifier("checkout-add")
                }
                .sheet(isPresented: $adding) { AddCheckout(machine: machine, paths: paths) }
                .region("machine-checkouts")
            }
        }
    }

    private var paths: [String] { machine.settings.chosen.checkouts.checkouts.map(\.path) }
}

private struct CheckoutRow: View {
    let path: String
    let repo: String
    var why = ""
    var online = true
    var remove: (() -> Void)?

    var body: some View {
        let waits = repo.isEmpty && why.isEmpty
        HStack(spacing: Kit.now.gap) {
            VStack(alignment: .leading, spacing: 0) {
                Text(verbatim: name).words(.body).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                under(waits)
            }
            .going(waits && online)
            .frame(maxWidth: .infinity, alignment: .leading)
            if let remove {
                RoundButton("xmark", label: "Remove \(name)", size: Kit.pick(32, pad: 32, mac: 24), action: remove)
                    .padding(.trailing, Kit.pick(-8, pad: -8, mac: -6))
                    .padding(.vertical, -4)
            }
        }
        .row()
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("checkout")
    }

    private var name: String { repo.isEmpty ? path : repo }

    @ViewBuilder private func under(_ waits: Bool) -> some View {
        if !repo.isEmpty {
            Text(verbatim: path)
                .font(Theme.code(Role.sub.size))
                .words(.sub)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .truncationMode(.middle)
        } else if !why.isEmpty {
            Text(Fmt.nice(why)).words(.sub).foregroundStyle(Theme.danger).fixedSize(horizontal: false, vertical: true)
        } else if waits, !online {
            Text("When it is back online").words(.sub).foregroundStyle(Theme.text2)
        }
    }
}

private struct AddCheckout: View {
    let machine: Protocol_V1_Machine
    let paths: [String]
    @State private var text = ""
    @FocusState private var typing: Bool

    var body: some View {
        let path = WorkerSetting.folder(text)
        PasskeySheet(
            title: machine.name, question: "Let agents work in a folder here?", id: "checkout",
            change: machine.changing(.checkouts(paths.filter { $0 != path } + [path])), ready: !path.isEmpty
        ) {
            TextField("Folder on \(machine.name)", text: $text, prompt: Text(verbatim: "/home/me/src/web").foregroundStyle(Theme.text3))
                .focused($typing)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                #endif
                .font(.role(.code))
                .field()
                .accessibilityIdentifier("checkout-path")
            Note("The top folder of a git repository. Sandboxed scripts can read it too.")
        }
        .onAppear { typing = true }
    }
}

extension Protocol_V1_MachineSettings {
    fileprivate static func checkouts(_ paths: [String]) -> Self {
        .with { $0.checkouts.checkouts = paths.map { path in .with { $0.path = path } } }
    }
}
