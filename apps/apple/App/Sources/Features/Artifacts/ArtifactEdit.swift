import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Your edit of an artifact's file in the app (docs/product/artifacts.md, Edits in the app): its whole text, and
/// Save, which makes the next version over the one open. A version that came in meanwhile refuses it, and says so.
struct ArtifactEditSheet: View {
    @Environment(Client.self) private var client
    @Environment(\.dismiss) private var dismiss
    let a: ArtifactVm
    let saved: () -> Void
    @State private var text = ""
    @State private var loaded: String?
    @State private var err = ""
    @State private var busy = false

    /// Whether you edit an artifact's file in the app: every kind but media, whose file names pictures and videos.
    static func editable(_ kind: String) -> Bool { kind != "media" }

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: 10) {
                Text(verbatim: a.entry).font(Theme.mono(13)).foregroundStyle(Theme.text3)
                TextEditor(text: $text)
                    .font(Theme.mono(15))
                    .scrollContentBackground(.hidden)
                    .padding(10)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.bg2))
                    .disabled(loaded == nil || busy)
                    .autocorrectionDisabled(a.kind != "doc")
                    .accessibilityLabel("\(a.entry) of \(a.title)")
                    .accessibilityIdentifier("artifact-edit-text")
                if !err.isEmpty {
                    Text(err).font(.scaled(size: 15)).foregroundStyle(Theme.danger).accessibilityIdentifier("artifact-edit-error")
                }
            }
            .padding(Theme.S.edge)
            .navigationTitle("Edit \(ArtifactWords.kind(a.kind))")
            .inlineTitle()
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save as v\(a.version + 1)") { Task { await save() } }
                        .disabled(busy || loaded == nil || text == loaded)
                        .accessibilityIdentifier("artifact-edit-save")
                }
            }
        }
        .sheetStyle()
        .task { await load() }
        .region("artifact-edit")
    }

    private func load() async {
        do {
            let t = try await ArtifactLoad.text(client.base, a)
            text = t
            loaded = t
        } catch {
            err = ArtifactLoad.words(error)
        }
    }

    private func save() async {
        busy = true
        err = ""
        let (project, name, base, words) = (a.project, a.name, a.version, text)
        do {
            _ = try await client.call(
                .artifactEdit(
                    .with {
                        $0.project = project
                        $0.name = name
                        $0.base = base
                        $0.text = words
                    }), { if case .artifactEdited(let x) = $0 { x } else { nil } })
            saved()
            dismiss()
        } catch {
            err = (error as? BrokerError)?.message ?? "Couldn\u{2019}t save it."
        }
        busy = false
    }
}
