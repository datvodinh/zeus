import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ChooseRepository: View {
    let project: Project
    @State private var open = false

    var body: some View {
        if project.repository.isEmpty {
            let several = project.repos.count > 1
            AskCard {
                AskWords(question: "\(several ? "Choose one repository" : "Choose a repository") for \(project.name)") {
                    Text(
                        several
                            ? "It names \(project.repos.count): \(RepoName.line(project.repos)). A project has one, and the others can become projects of their own."
                            : "Memory, schedules and files are kept there."
                    )
                    .words(.sub)
                    .foregroundStyle(Theme.text2)
                    .fixedSize(horizontal: false, vertical: true)
                }
                Button("Choose a Repository") { open = true }
                    .buttonStyle(.main.wide)
                    .accessibilityIdentifier("choose-repository-open")
            }
            .frame(maxWidth: Kit.wide ? 440 : .infinity)
            .region("choose-repository")
            .sheet(isPresented: $open) { Chooser(project: project).region("choose-repository-sheet") }
        }
    }
}

private struct Chooser: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: Project
    @State private var reach = Reach()
    @State private var choice = ""
    @State private var busy = false
    @State private var failed = ""

    private var repo: String {
        choice.isEmpty ? reach.repos.first { $0.takenBy.isEmpty && project.repos.contains($0.name) }?.name ?? "" : choice
    }

    var body: some View {
        SheetPage("Choose a Repository", size: .tall) {
            RepositoryList(reach: reach, repo: repo) { choice = $0 }
            if !failed.isEmpty { Note(failed).foregroundStyle(Theme.danger).accessibilityIdentifier("choose-repository-failed") }
        } foot: {
            Button(busy ? "Saving" : "Choose") { Task { await save() } }
                .buttonStyle(.main.wide)
                .disabled(repo.isEmpty || busy)
                .accessibilityIdentifier("sheet-primary")
        }
        .task { await reach.load(client) }
    }

    private func save() async {
        busy = true
        failed = ""
        defer { busy = false }
        var update = Protocol_V1_ProjectUpdate(project)
        update.repository = repo
        update.avatar = ""
        do {
            _ = try await client.send(.projectUpdate(update))
            await model.loadProjects()
            dismiss()
        } catch {
            failed = error.localizedDescription
        }
    }
}
