import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Deleting a project (contract 18), from the Archived list only: what goes and what stays, then Cancel and Delete
/// (red). Delete asks for Face ID with the device key only when the broker wants it; a refusal shows its line over
/// the buttons.
struct DeleteProjectSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let project: Project
    @State private var busy = false
    @State private var error = ""

    /// What goes and what stays, in the prototype's words.
    static func words(_ p: Project, names: [String: String]) -> (goes: String, stays: String) {
        let on = names[p.coordinatorMachine] ?? ""
        let place = on.isEmpty ? "" : ", on \(on)\(p.coordinatorStandby.isEmpty ? "" : " and its standby")"
        let goes = "Its chat, threads, files, schedules and memory go\(place), and so does its backup. This can\u{2019}t be undone."
        let stays = p.repository.isEmpty ? "" : "The repository \(p.repository) on GitHub is not touched."
        return (goes, stays)
    }

    var body: some View {
        let names = Dictionary(client.fleet().machines.map { ($0.id, $0.name) }, uniquingKeysWith: { a, _ in a })
        let w = Self.words(project, names: names)
        VStack(alignment: .leading, spacing: 14) {
            Text("Delete \(project.name)?")
                .font(.scaled(size: 20, weight: .semibold))
                .foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("delete-title")
            Text(w.goes).font(Theme.F.body).foregroundStyle(Theme.text)
            if !w.stays.isEmpty {
                Text(w.stays).font(Theme.F.body).foregroundStyle(Theme.text2)
            }
            Spacer(minLength: 0)
            if !error.isEmpty {
                Text(error).font(Theme.F.body).foregroundStyle(Theme.danger).accessibilityIdentifier("delete-error")
            }
            HStack(spacing: 10) {
                Button {
                    dismiss()
                } label: {
                    Text("Cancel").frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillLarge)
                .accessibilityIdentifier("delete-cancel")
                Button {
                    Task { await go() }
                } label: {
                    ZStack {
                        Text("Delete").opacity(busy ? 0 : 1)
                        if busy { ProgressView() }
                    }
                    .frame(maxWidth: .infinity)
                }
                .buttonStyle(.pillDestructiveLarge)
                .disabled(busy)
                .accessibilityIdentifier("delete-confirm")
            }
        }
        .padding(.horizontal, Theme.S.edge)
        .padding(.vertical, 20)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.bg2.ignoresSafeArea())
        .presentationDetents([.medium])
        .sheetStyle()
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func go() async {
        busy = true
        error = ""
        defer { busy = false }
        var req = Protocol_V1_ProjectDelete()
        req.id = project.id
        do {
            try await ApproveDraft.stepped(.projectDelete(req), client: client, model: model)
            model.haptic(.success)
            await model.loadProjects()
            dismiss()
        } catch {
            self.error = error.localizedDescription
        }
    }
}
