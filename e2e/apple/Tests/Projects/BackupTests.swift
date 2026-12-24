import XCTest

/// Settings > Backup: off shows one button; turning it on shows the recovery phrase once, with one way out, and the
/// broker then has the public half of its key and nothing else.
final class BackupTests: AppCase {
    func testTurningBackupOnShowsThePhraseOnce() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        _ = try await broker.project("Billing web", on: first)
        try await launch()
        openSettings()
        tap("go-backup")
        see(el("backup-off"))
        tap("backup-on")
        see(el("phrase-sheet"))
        see(el("phrase-words"))
        tap("phrase-copy")
        tap("phrase-saved")
        try await eventually("the broker has the backup key") {
            let got = try await broker.do(["backupList": [String: Any]()])
            return !(((got["backups"] as? [String: Any])?["publicKey"] as? String) ?? "").isEmpty
        }
        see(el("backup-row"))
        see(el("backup-turn-off"))
        // A new phrase takes two presses: the row says first what it does to the old one.
        tap("backup-new-phrase")
        try await eventually("the row asks once more") { self.el("backup-new-phrase").label.contains("Replace the Phrase") }
    }
}
