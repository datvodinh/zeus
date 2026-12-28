import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Backup: View {
    private enum Asks { case nothing, new, off }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var words = ""
    @State private var asks = Asks.nothing

    var body: some View {
        Group {
            if let kept = Stores.backups.now {
                if kept.publicKey.isEmpty { off } else { SettingsRows { on(kept) } }
            } else {
                SettingsRows { Color.clear.frame(height: 28) }
            }
        }
        .keeps(Stores.backups)
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .sheet(isPresented: Binding(get: { !words.isEmpty }, set: { if !$0 { words = "" } })) {
            PhraseSheet(words: words) { words = "" }
        }
    }

    private var off: some View {
        Nothing("An encrypted copy of every project", mood: .sleep, size: Kit.pick(170, pad: 170, mac: 120)) {
            Button("Turn On Backup", action: make).buttonStyle(.main).accessibilityIdentifier("backup-on")
        }
        .screen()
        .region("backup-off")
    }

    @ViewBuilder private func on(_ kept: Protocol_V1_Backups) -> some View {
        Rows {
            ForEach(kept.backups, id: \.project) { b in
                Cell(model.project(b.project)?.name ?? b.project, value: b.atMs > 0 ? BackupWords.time(b.atMs) : waits(b.waitsFor))
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("backup-row")
            }
        }
        .region("backup-list")
        Rows {
            Cell(asks == .new ? "Replace the Phrase" : "New Backup Phrase") { if asks == .new { make() } else { asks = .new } }
                .accessibilityIdentifier("backup-new-phrase")
        }
        Rows {
            Cell(asks == .off ? "Turn Off for Every Project" : "Turn Off Backup", danger: true) {
                if asks == .off { Task { await seal(for: "") } } else { asks = .off }
            }
            .accessibilityIdentifier("backup-turn-off")
        }
    }

    private func waits(_ machine: String) -> String {
        client.fleet().machines.first { $0.id == machine }.map { "Waits for \($0.name)" } ?? "Waits"
    }

    private func make() {
        Task {
            do {
                let made = try BackupWords.make()
                guard await seal(for: try backupPublicKey(words: made)) else { return }
                words = made
                model.haptic(.success)
            } catch {
                model.show(error.localizedDescription)
            }
        }
    }

    @discardableResult
    private func seal(for key: String) async -> Bool {
        asks = .nothing
        do {
            let kept = try await client.call(.backupKeySet(.with { $0.publicKey = key })) { if case .backups(let x) = $0 { x } else { nil } }
            Stores.backups.take(kept, from: client)
            return true
        } catch {
            model.show(error.localizedDescription)
            return false
        }
    }
}
