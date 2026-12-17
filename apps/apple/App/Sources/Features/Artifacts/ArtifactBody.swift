import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A page, on the content host in a web view of its own: no cookie, no storage of the app's and no request to its
/// server reach it, and the host's headers keep it off the internet. Its rows come through its bridge; rowsMs is
/// when they last changed.
struct ArtifactPage: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    var rowsMs: Int64 = 0
    @State private var url: URL?
    @State private var err = ""

    var body: some View {
        Group {
            if !err.isEmpty {
                ArtifactFailed(title: a.title, err: err) { await load() }
            } else if let url {
                ArtifactWeb(url: url, rows: ArtifactRowsLink(client: client, project: a.project, name: a.name, writes: true, rowsMs: rowsMs))
                    .id(url)
                    .ignoresSafeArea(edges: .bottom)
            } else {
                Color.clear
            }
        }
        .task(id: a.version) { await load() }
    }

    private func load() async {
        err = ""
        do {
            url = try await ArtifactLoad.page(client.base, a)
        } catch {
            err = ArtifactLoad.words(error)
        }
    }
}

/// A version that could not be read, with the way to try again when another try could help.
struct ArtifactFailed: View {
    let title: String
    let err: String
    var retry: (@MainActor () async -> Void)?

    var body: some View {
        StateView(
            scene: .error, title: "Couldn\u{2019}t open \(title)", line: err, button: retry == nil ? nil : "Try Again", buttonID: "artifact-retry", glass: true,
            action: retry
        )
        .region("artifact-failed")
    }
}

/// How the viewer reads a version the app draws: its entry from the project's computer, into the core's view of it.
enum ArtifactRead {
    @MainActor
    static func body(_ base: URL, _ a: ArtifactVm) async throws -> ArtifactBodyVm {
        let lone = a.kind == "media" && a.entry != "media.json"
        let text = lone ? "" : try await ArtifactLoad.text(base, a)
        return artifactBody(kind: a.kind, entry: a.entry, text: text)
    }
}

extension ArtifactBodyVm {
    /// The anchors its parts carry, which comments pin to.
    var anchors: [String] {
        slides.map(\.anchor) + (table?.rows.map(\.anchor) ?? []) + (diagram?.nodes.map(\.anchor) ?? []) + items.map(\.anchor)
            + sections.map(\.anchor).filter { !$0.isEmpty }
    }

    /// What a part is called, by its anchor: "Slide 2 · +18%", a row's first cell, a box's words; the artifact's title
    /// for the whole of it.
    func label(_ anchor: String, title: String) -> String {
        guard !anchor.isEmpty else { return title }
        let all =
            slides.map { ($0.anchor, $0.label) } + (table?.rows.map { ($0.anchor, $0.label) } ?? []) + (diagram?.nodes.map { ($0.anchor, $0.label) } ?? [])
            + items.map { ($0.anchor, $0.label) } + sections.map { ($0.anchor, $0.label) }
        return all.first { $0.0 == anchor }?.1 ?? title
    }
}
