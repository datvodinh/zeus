import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadMade: View {
    private struct Piece: Identifiable {
        let id: String
        let icon: String
        let name: String
        let route: Route
    }

    static var high: CGFloat { CGFloat(Kit.pick(36, pad: 34, mac: 26)).grown }

    @Environment(Nav.self) private var nav
    let t: ThreadVm
    var run: String?
    let artifacts: [ArtifactVm]
    let files: [Protocol_V1_FileEntry]

    var body: some View {
        let pieces = pieces
        ViewThatFits(in: .horizontal) {
            ForEach((1...max(1, min(4, pieces.count))).reversed(), id: \.self) { n in row(pieces, n) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .frame(height: Self.high)
    }

    private var pieces: [Piece] {
        artifacts.map { Piece(id: "artifact:\($0.name)", icon: ArtifactWords.icon($0.kind), name: $0.title, route: .artifact($0.project, $0.name)) }
            + files.map {
                Piece(
                    id: "file:\($0.path)", icon: FileKind.icon($0.path, mime: $0.mime), name: $0.name,
                    route: .file(FileSpot(project: t.project, path: $0.path)))
            }
    }

    private func row(_ pieces: [Piece], _ n: Int) -> some View {
        HStack(spacing: 8) {
            if let run {
                Button {
                    nav.open(.thread(t.id))
                } label: {
                    LivePicture(run: run, size: CGSize(width: Self.high * 1.6, height: Self.high), radius: 10) {
                        Theme.rounded(10).fill(Theme.fill).frame(width: Self.high * 1.6, height: Self.high)
                    }
                }
                .buttonStyle(.press)
                .accessibilityLabel("Using an app")
                .accessibilityIdentifier("thread-picture")
            }
            ForEach(pieces.prefix(n)) { chip($0) }
            if pieces.count > n {
                Text(verbatim: "+\(pieces.count - n)")
                    .words(.sub, .medium)
                    .monospacedDigit()
                    .foregroundStyle(Theme.text2)
                    .fixedSize()
                    .padding(.leading, 2)
            }
        }
    }

    private func chip(_ piece: Piece) -> some View {
        let zoom = "\(t.id) \(piece.id)"
        return Button {
            nav.open(piece.route, from: zoom)
        } label: {
            FileChip(icon: piece.icon, name: piece.name, high: Self.high, edged: Kit.wide)
        }
        .buttonStyle(.press)
        .zooms(from: zoom)
        .accessibilityIdentifier("thread-made")
    }
}

struct FileChip: View {
    let icon: String
    let name: String
    var high: CGFloat = 44
    /// With a thin line around it, for a chip that stands on the page itself.
    var edged = false

    var body: some View {
        let shape = Theme.rounded(high * 0.34)
        HStack(spacing: 7) {
            Image(systemName: icon).font(.system(size: (high * 0.4).rounded())).foregroundStyle(Theme.text2).accessibilityHidden(true)
            Text(verbatim: name).words(.sub).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
        }
        .padding(.leading, high * 0.3)
        .padding(.trailing, high * 0.36)
        .frame(height: high)
        .background(edged ? Theme.bg3 : Theme.fill, in: shape)
        .overlay { if edged { shape.strokeBorder(Theme.sep) } }
    }
}
