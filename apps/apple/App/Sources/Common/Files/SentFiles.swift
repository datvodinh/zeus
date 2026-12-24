import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct SentFile: Equatable, Identifiable {
    let path: String
    var size: Int64 = 0
    var mime = ""
    var preview: Data?

    var id: String { path }
    var isPicture: Bool { FileKind(path, mime: mime) == .picture }
}

extension SentFile {
    init(_ f: FileRefVm) {
        self.init(path: f.path, size: f.size, mime: f.mime)
    }
}

struct SentFiles: View {
    @Environment(Nav.self) private var nav: Nav?
    let project: String
    let files: [SentFile]
    var waits = false

    var body: some View {
        let pictures = files.filter(\.isPicture)
        let others = files.filter { !$0.isPicture }
        Sided(.trailing, most: Kit.wide ? .infinity : 312, part: Kit.wide ? 0.72 : 0.88) {
            VStack(alignment: .trailing, spacing: 8) {
                if pictures.count == 1, let one = pictures.first { picture(one, alone: true) }
                if pictures.count > 1 || !others.isEmpty {
                    Wrap(spacing: 8, trailing: true) {
                        if pictures.count > 1 { ForEach(pictures) { picture($0, alone: false) } }
                        ForEach(others) { file($0) }
                    }
                }
            }
        }
        .waiting(waits)
    }

    private func picture(_ f: SentFile, alone: Bool) -> some View {
        Button {
            open(f)
        } label: {
            SentPicture(project: project, file: f, alone: alone)
        }
        .buttonStyle(.press)
        .disabled(waits)
        .zooms(from: "sent:\(f.path)")
        .accessibilityLabel(FileWords.base(f.path))
        .accessibilityIdentifier("sent-image")
    }

    private func file(_ f: SentFile) -> some View {
        FileCard(name: FileWords.base(f.path)) {
            open(f)
        } art: {
            FileArt(project: project, path: f.path, mime: f.mime, size: f.size)
        }
        .frame(width: 148)
        .zooms(from: "sent:\(f.path)")
        .accessibilityIdentifier("sent-file")
    }

    private func open(_ f: SentFile) {
        nav?.open(.file(FileSpot(project: project, path: f.path)), from: "sent:\(f.path)")
    }
}

private struct SentPicture: View {
    @Environment(Client.self) private var client
    let project: String
    let file: SentFile
    let alone: Bool
    @State private var image: PlatformImage?

    var body: some View {
        Group {
            if alone {
                if let image {
                    Fitted(high: 280) { Image(platform: image).resizable().accessibilityHidden(true) }.pictured(Kit.now.radius.card)
                } else {
                    Theme.rounded(Kit.now.radius.card).fill(Theme.bg2).frame(width: 210, height: 280)
                }
            } else {
                Color.clear
                    .frame(width: 148, height: 111)
                    .overlay {
                        if let image { Image(platform: image).resizable().scaledToFill().accessibilityHidden(true) } else { Theme.bg2 }
                    }
                    .pictured()
            }
        }
        .task(id: file.path) {
            if let preview = file.preview { image = PlatformImage(data: preview) }
            guard image == nil, let url = FileLink.thumb(client.base, project, file.path) else { return }
            guard let (data, _) = try? await URLSession.shared.data(from: url) else { return }
            image = PlatformImage(data: data)
        }
    }
}

private struct Fitted: Layout {
    let high: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let own = subviews.first?.sizeThatFits(.unspecified), own.width > 0, own.height > 0 else { return .zero }
        let k = min(1, (proposal.width ?? own.width) / own.width, high / own.height)
        return CGSize(width: own.width * k, height: own.height * k)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        subviews.first?.place(at: bounds.origin, proposal: ProposedViewSize(bounds.size))
    }
}
