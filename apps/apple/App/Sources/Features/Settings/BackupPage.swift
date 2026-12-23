import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

/// Backup (component 56): a sealed copy of every project, kept by the broker and opened only by the recovery
/// phrase. Off shows Mochi and one button. On shows each project with its last backup, a new phrase, and turning it
/// off, which deletes the sealed copies; both ask once at their row. The phrase is made here and shown once.
struct BackupPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var list: Protocol_V1_Backups?
    @State private var words = ""
    @State private var asks = ""
    @State private var error = ""

    var body: some View {
        Group {
            if let list, !list.publicKey.isEmpty {
                on(list)
            } else if list != nil {
                off
            } else {
                Color.clear
            }
        }
        .navigationTitle("Backup")
        .inlineTitle()
        .region("backup-page")
        .task { await load() }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .sheet(isPresented: Binding(get: { !words.isEmpty }, set: { if !$0 { words = "" } })) {
            PhraseSheet(words: words) { words = "" }
        }
    }

    private var off: some View {
        VStack(spacing: 12) {
            Spacer()
            Face(mood: .ready, size: 150, seat: .large)
            Text("A sealed copy\nof every project")
                .font(.scaled(size: 19))
                .foregroundStyle(Theme.text2)
                .multilineTextAlignment(.center)
            Spacer()
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger) }
            Button("Turn On Backup") { make() }
                .buttonStyle(.pillPrimaryLarge)
                .accessibilityIdentifier("backup-on")
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, Theme.mac ? 20 : 26)
        .region("backup-off")
    }

    private func on(_ list: Protocol_V1_Backups) -> some View {
        let machines = client.fleet().machines
        return Page(spacing: 22) {
            Group2 {
                ForEach(Array(list.backups.enumerated()), id: \.element.project) { i, b in
                    if i > 0 { Sep() }
                    Cell(model.project(b.project)?.name ?? b.project) {
                        if b.atMs > 0 {
                            Text(verbatim: BackupWords.time(b.atMs)).monospacedDigit().foregroundStyle(Theme.text2)
                        } else {
                            let waits = machines.first { $0.id == b.waitsFor }
                            StatusWords(.offline, waits.map { "Waiting for \($0.name)" } ?? "Waiting")
                        }
                    }
                    .frame(minHeight: 64)
                    .accessibilityIdentifier("backup-row")
                }
            }
            Group2 {
                ask("new", "New Recovery Phrase", confirm: "Replace the Phrase", red: false) { make() }
            }
            Group2 {
                ask("off", "Turn Off Backup", confirm: "Turn Off Backup", red: true) { turnOff() }
            }
            if !error.isEmpty { Text(error).font(Theme.F.footnote).foregroundStyle(Theme.danger).padding(.horizontal, 4) }
        }
    }

    /// A centered row that asks once: the first tap shows what it will do, the second does it.
    private func ask(_ id: String, _ label: String, confirm: String, red: Bool, _ act: @escaping () -> Void) -> some View {
        Button {
            if asks == id {
                asks = ""
                act()
            } else {
                asks = id
            }
        } label: {
            Text(asks == id ? confirm : label)
                .font(.scaled(size: 17, weight: asks == id ? .semibold : .regular))
                .foregroundStyle(red ? Theme.danger : Theme.text)
                .frame(maxWidth: .infinity, minHeight: Theme.S.cellHeight)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier(id == "new" ? "backup-new-phrase" : "backup-turn-off")
    }

    private func load() async {
        list = try? await client.call(.backupList(.init()), { if case .backups(let x) = $0 { x } else { nil } })
    }

    /// A new phrase: its public half goes to the broker, then the words are shown.
    private func make() {
        error = ""
        Task {
            do {
                let made = try BackupWords.make()
                let key = try backupPublicKey(words: made)
                list = try await client.call(.backupKeySet(.with { $0.publicKey = key }), { if case .backups(let x) = $0 { x } else { nil } })
                words = made
                model.haptic(.success)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }

    private func turnOff() {
        error = ""
        Task {
            do {
                list = try await client.call(.backupKeySet(.init()), { if case .backups(let x) = $0 { x } else { nil } })
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}
