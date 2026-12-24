import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactThumb: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm

    var body: some View {
        if a.kind == "html" {
            PagePicture(a: a)
        } else {
            Paper {
                if KindPreview.draws(a.kind) {
                    KindPreview(a: a)
                } else {
                    MarkdownText(a.excerpt, pictures: ArtifactLoad.pictures(client.base, a))
                        .environment(\.reading, .paper)
                        .environment(\.ink, Theme.text2)
                }
            }
        }
    }
}

private struct PagePicture: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    @State private var url: URL?

    var body: some View {
        GeometryReader { box in
            if let url {
                ArtifactWeb(
                    url: url, zoom: max(0.05, box.size.width / 720), preview: true,
                    rows: ArtifactRowsLink(client: client, project: a.project, name: a.name, writes: false, rowsMs: a.rowsMs)
                )
                .id(url)
            }
        }
        .background(Theme.paper)
        .allowsHitTesting(false)
        .accessibilityHidden(true)
        .task(id: a.version) { url = try? await ArtifactLoad.page(client.base, a) }
    }
}
