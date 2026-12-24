import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct KindPreview: View {
    @Environment(Client.self) private var client
    let a: ArtifactVm
    @State private var b: ArtifactBodyVm?

    static func draws(_ kind: String) -> Bool { ["deck", "table", "chart", "diagram", "media"].contains(kind) }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            if let b, b.error.isEmpty {
                if !b.title.isEmpty {
                    Text(b.title).font(.system(size: 22, weight: .bold)).tracking(-0.5).foregroundStyle(Theme.text).lineLimit(2)
                }
                start(b)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .task(id: a.version) { b = try? await ArtifactLoad.body(client.base, a) }
    }

    @ViewBuilder private func start(_ b: ArtifactBodyVm) -> some View {
        if let slide = b.slides.first {
            SlideCard(s: slide, a: a)
        } else if let chart = b.chart {
            ArtifactChart(c: chart)
        } else if let diagram = b.diagram {
            ArtifactDiagram(d: diagram, whole: true)
        } else if let table = b.table {
            ArtifactTable(t: table, most: 12, preview: true)
        } else if let item = b.items.first {
            ArtifactMediaItem(item: item, a: a, still: true)
        }
    }
}
