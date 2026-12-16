import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// What the viewer shows of a version: a doc the app draws, or a page in its own web view.
struct ArtifactBody: View {
    let a: ArtifactVm
    /// Filling the window: a doc reads in a wider column.
    var wide = false

    var body: some View {
        if a.kind == "html" {
            ArtifactPage(a: a)
        } else {
            ArtifactDoc(a: a, wide: wide)
        }
    }
}

/// A doc, drawn by the app as Markdown: nothing in it runs, and its pictures come only from its own files.
private struct ArtifactDoc: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    let wide: Bool
    @State private var text: String?
    @State private var err = ""

    var body: some View {
        Group {
            if !err.isEmpty {
                ArtifactFailed(title: a.title, err: err) { await load() }
            } else if let text {
                ScrollView {
                    MarkdownStack(
                        blocks: MarkdownBlocks.parse(text, images: true), project: nil, size: 17,
                        pictures: ArtifactLoad.pictures(client.base, a)
                    )
                    .textSelection(.enabled)
                    .frame(maxWidth: wide ? 860 : 720)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.top, 8)
                    .padding(.bottom, 40)
                    .frame(maxWidth: .infinity)
                }
                .region("artifact-doc")
            } else {
                Color.clear
            }
        }
        .task(id: a.version) { await load() }
    }

    private func load() async {
        err = ""
        do {
            text = try await ArtifactLoad.text(client.base, a)
        } catch {
            err = ArtifactLoad.words(error)
        }
    }
}

/// A page, on the content host in a web view of its own: no cookie, no storage of the app's and no request to its
/// server reach it, and the host's headers keep it off the internet.
private struct ArtifactPage: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    @State private var url: URL?
    @State private var err = ""

    var body: some View {
        Group {
            if !err.isEmpty {
                ArtifactFailed(title: a.title, err: err) { await load() }
            } else if let url {
                ArtifactWeb(url: url).ignoresSafeArea(edges: .bottom)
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

private struct ArtifactFailed: View {
    let title: String
    let err: String
    let retry: @MainActor () async -> Void

    var body: some View {
        StateView(
            scene: .error, title: "Couldn\u{2019}t open \(title)", line: err, button: "Try Again", buttonID: "artifact-retry", glass: true,
            action: retry
        )
        .region("artifact-failed")
    }
}
