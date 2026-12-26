import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct ChooseRepository: View {
    @Environment(AppModel.self) private var model
    let project: Project
    var alone = false
    @State private var open = false
    @State private var closed = false

    var body: some View {
        let several = project.repos.count > 1
        FadesOut(on: project.needsRepository && !closed && !project.closed.contains("repository"), moves: alone ? .settle : nil) {
            AskCard {
                AskWords(
                    question: "\(several ? "Choose one repository" : "Choose a repository") for \(project.name)",
                    corner: Corner(id: "choose-repository-close", action: close)
                ) {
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
            .sheet(isPresented: $open) { RepositorySheet(project: project) }
        }
    }

    private func close() {
        closed = true
        Task { closed = await model.setFlags(project.id, close: "repository") }
    }
}
