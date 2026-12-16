import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The Overview's artifacts, above its threads (docs/product/artifacts.md, The Overview): "Artifacts · N" folds the
/// row, See all opens every one in a grid, and the newest come first as live previews that page sideways.
struct ArtifactsRow: View {
    @Environment(Nav.self) private var nav
    @AppStorage("artifactsFolded") private var folded = false
    let project: String
    let artifacts: [ArtifactVm]

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Button {
                    withAnimation(.easeOut(duration: 0.2)) { folded.toggle() }
                } label: {
                    HStack(spacing: 6) {
                        Text("Artifacts\(Text(verbatim: " \u{00B7} \(artifacts.count)").foregroundStyle(Theme.text3))")
                            .font(.scaled(size: 17, weight: .medium))
                            .foregroundStyle(Theme.text2)
                        Image(systemName: "chevron.down")
                            .font(.scaled(size: 13, weight: .semibold))
                            .foregroundStyle(Theme.text3)
                            .rotationEffect(.degrees(folded ? -90 : 0))
                            .accessibilityHidden(true)
                    }
                    .frame(minHeight: 44)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityValue(folded ? "Folded" : "Open")
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("artifacts-fold")
                Spacer(minLength: 0)
                Button {
                    nav.open(.artifacts(project))
                } label: {
                    Text("See all").font(.scaled(size: 16, weight: .medium)).foregroundStyle(Theme.text2)
                        .frame(minHeight: 44)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("artifacts-all")
            }
            .padding(.top, 10)
            if !folded {
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(alignment: .top, spacing: 12) {
                        ForEach(artifacts, id: \.name) { a in
                            ArtifactPreview(a: a, tile: nav.desk ? 124 : 158, margin: nav.desk ? 14 : 18)
                                .frame(width: nav.desk ? 196 : 252)
                        }
                    }
                    .scrollTargetLayout()
                }
                .contentMargins(.horizontal, 16, for: .scrollContent)
                .scrollTargetBehavior(.viewAligned)
                .padding(.horizontal, -16)
                .transition(.opacity)
            }
        }
        .region("artifacts-row")
    }
}
