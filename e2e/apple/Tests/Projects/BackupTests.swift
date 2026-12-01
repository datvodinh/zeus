import XCTest

/// Account > Backup (component 56): off shows one button; turning it on shows the recovery phrase once, with one
/// way out, and the broker then has the public half of its key and nothing else.
final class BackupTests: AppCase {
    func testTurningBackupOnShowsThePhraseOnce() async throws {
        try XCTSkipIf(wide)
        try await broker.onboarded()
        let first = try await broker.machine("linux-01")
        _ = try await broker.do(["projectCreate": ["name": "Billing web", "coordinatorMachine": first]])
        try await launch()
        openSettings()
        tap("backup")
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
        see(el("backup-new-phrase"))
        see(el("backup-turn-off"))
    }
}
