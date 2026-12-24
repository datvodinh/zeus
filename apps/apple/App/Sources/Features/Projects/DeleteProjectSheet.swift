import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeleteProjectSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: Project
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        SheetPage("Delete \(project.name)?") {
            VStack(alignment: .leading, spacing: 12) {
                Text(goes).foregroundStyle(Theme.text2)
                if !project.repository.isEmpty {
                    Text("The repository \(project.repository) on GitHub is not touched.").foregroundStyle(Theme.text3)
                }
                if !error.isEmpty { Text(error).foregroundStyle(Theme.danger).accessibilityIdentifier("delete-error") }
            }
            .words(.body)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, Kit.pick(6, pad: 4, mac: 4))
        } foot: {
            Button(busy ? "Deleting" : "Delete") { Task { await go() } }
                .buttonStyle(.danger.wide)
                .disabled(busy)
                .accessibilityIdentifier("delete-confirm")
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
        .region("delete-sheet")
    }

    private var goes: String {
        let host = client.fleet().machines.first { $0.id == project.coordinatorMachine }?.name ?? ""
        let place = host.isEmpty ? "" : ", on \(host)\(project.coordinatorStandby.isEmpty ? "" : " and its standby")"
        return "Its chat, threads, files, schedules and memory go\(place), and so does its backup. This can\u{2019}t be undone."
    }

    private func go() async {
        busy = true
        error = ""
        defer { busy = false }
        do {
            try await model.stepped(.projectDelete(.with { $0.id = project.id }))
            model.haptic(.success)
            await model.loadProjects()
            dismiss()
        } catch {
            self.error = Self.words(error)
        }
    }

    private static func words(_ error: any Error) -> String {
        guard let e = error as? BrokerError else { return "Couldn\u{2019}t delete the project" }
        if e.reason == "update_computer" { return Fmt.nice(e.message) }
        if e.code == "forbidden" { return "Confirm with your passkey to delete this project." }
        return e.message.isEmpty ? "Couldn\u{2019}t delete the project" : Fmt.nice(e.message)
    }
}
