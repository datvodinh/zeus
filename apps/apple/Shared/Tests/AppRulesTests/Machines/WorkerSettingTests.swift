import AppRules
import Testing

/// The rows of a worker's settings read as the web's.
struct WorkerSettingTests {
    private func row(chosen: String?, applied: String = "off", on worker: WorkerSetting.Worker = .init()) -> WorkerSetting.Standing {
        WorkerSetting.editor.standing(chosen: chosen, applied: applied, on: worker)
    }

    @Test func aRowStandsAsTheWorkerSays() {
        #expect(row(chosen: nil) == .open)
        #expect(row(chosen: "vscode", applied: "vscode") == .open)
        #expect(row(chosen: "vscode") == .applying)
        #expect(row(chosen: "vscode", on: .init(online: false)) == .offline)
        #expect(row(chosen: "vscode", on: .init(errors: ["editor": "gone"])) == .failed("gone"))
        #expect(row(chosen: "vscode", on: .init(errors: ["idle": "other"])) == .applying)
        #expect(row(chosen: "vscode", on: .init(local: ["editor"])) == .local)
        #expect(row(chosen: "vscode", on: .init(locked: true, local: ["editor"])) == .locked)
    }

    @Test func whatIsSetOnTheMachineItselfIsNotYoursToChange() {
        #expect([.open, .applying, .offline, .failed("x")].allSatisfy { (s: WorkerSetting.Standing) in s.isYours })
        #expect(![.local, .locked].contains { (s: WorkerSetting.Standing) in s.isYours })
        #expect(WorkerSetting.Standing.failed("it's gone").refusal == "it\u{2019}s gone")
    }

    @Test func anEditorThatIsGoneStaysInTheMenu() {
        #expect(WorkerSetting.editorNames(found: ["code-server"], now: "off") == ["off", "code-server"])
        #expect(WorkerSetting.editorNames(found: ["code-server"], now: "vscode") == ["off", "code-server", "vscode"])
    }

    @Test func anEditorTheWorkerInstallsSaysSo() {
        #expect(WorkerSetting.editorNames(found: ["code-server"], installs: ["vscode"], now: "off") == ["off", "code-server", "vscode"])
        #expect(WorkerSetting.editorNames(found: [], installs: ["vscode"], now: "vscode") == ["off", "vscode"])
        #expect(WorkerSetting.editorChoice("vscode", installs: ["vscode"], now: "off") == "Install VS Code")
        #expect(WorkerSetting.editorChoice("vscode", installs: ["vscode"], now: "vscode") == "VS Code")
        #expect(WorkerSetting.editorQuestion("vscode", installs: ["vscode"]) == "Install VS Code and turn it on?")
        #expect(WorkerSetting.editorQuestion("vscode", installs: []) == "Turn on the editor?")
    }

    @Test func names() {
        #expect(["off", "code-server", "vscode"].map(WorkerSetting.editorName) == ["Off", "code-server", "VS Code"])
        #expect([5, 60].map(WorkerSetting.idleName) == ["After 5 min", "After 1 hour"])
    }

    @Test func aFolderAsTyped() {
        #expect(WorkerSetting.folder(" /srv/web// ") == "/srv/web")
        #expect(WorkerSetting.folder("/") == "/")
        #expect(WorkerSetting.folder("  ").isEmpty)
    }
}
