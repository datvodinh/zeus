import AppRules
import ClientKit
import DesignSystem
import SwiftUI

@MainActor
@Observable
final class RepositoryChoice {
    let reach = Reach()
    var picked = ""
    private(set) var busy = false
    private(set) var failed = ""

    func repo(_ project: Project) -> String {
        picked.isEmpty ? reach.repos.first { $0.takenBy.isEmpty && project.repos.contains($0.name) }?.name ?? "" : picked
    }

    func save(_ project: Project, _ model: AppModel, _ client: Client) async -> Bool {
        busy = true
        failed = ""
        defer { busy = false }
        var update = Protocol_V1_ProjectUpdate(project)
        update.repository = repo(project)
        update.avatar = ""
        do {
            _ = try await client.send(.projectUpdate(update))
            await model.loadProjects()
            return true
        } catch {
            failed = error.localizedDescription
            return false
        }
    }
}

struct RepositorySheet: View {
    @Environment(\.dismiss) private var dismiss
    let project: Project
    @State private var choice = RepositoryChoice()

    var body: some View {
        SheetPage("Choose a Repository", size: .tall) {
            RepositoryChoices(project: project, choice: choice)
        } foot: {
            ChooseButton(project: project, choice: choice) { dismiss() }
        }
        .region("choose-repository-sheet")
    }
}

struct RepositoryChoices: View {
    @Environment(Client.self) private var client
    let project: Project
    let choice: RepositoryChoice

    var body: some View {
        RepositoryList(reach: choice.reach, repo: choice.repo(project)) { choice.picked = $0 }
            .task { await choice.reach.load(client) }
        if !choice.failed.isEmpty { Note(choice.failed, danger: true).accessibilityIdentifier("choose-repository-failed") }
    }
}

struct ChooseButton: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let project: Project
    let choice: RepositoryChoice
    let done: () -> Void

    var body: some View {
        Button(choice.busy ? "Saving" : "Choose") { Task { if await choice.save(project, model, client) { done() } } }
            .buttonStyle(.main.wide)
            .disabled(choice.repo(project).isEmpty || choice.busy)
            .accessibilityIdentifier("sheet-primary")
    }
}
