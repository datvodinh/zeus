import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Tray: View {
    let project: String
    let items: [Attachments.Item]

    var body: some View {
        ScrollView(.horizontal) {
            HStack(alignment: .top, spacing: 8) {
                ForEach(items) { TrayTile(project: project, item: $0).transition(.scale(scale: 0.8).combined(with: .opacity)) }
            }
            .padding(.horizontal, 10)
            .padding(.top, 10)
            .padding(.bottom, 2)
        }
        .scrollIndicators(.never)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("composer-tray")
    }
}

private struct TrayTile: View {
    @Environment(Client.self) private var client
    let project: String
    let item: Attachments.Item

    var body: some View {
        Group { if item.isImage { picture } else { file } }
            .pictured(17)
            .overlay(alignment: .topTrailing) { remove }
            .accessibilityElement(children: .contain)
            .accessibilityLabel(item.name)
            .accessibilityIdentifier(id)
    }

    private var picture: some View {
        ZStack {
            Theme.fill
            TrayPicture(project: project, item: item).opacity(item.state == .ready ? 1 : 0.5)
            over
        }
        .frame(width: 92, height: 69)
    }

    private var file: some View {
        HStack(spacing: 10) {
            ZStack {
                RowIcon(FileKind.icon(item.name, mime: item.mime)).opacity(item.state == .ready ? 1 : 0)
                over
            }
            VStack(alignment: .leading, spacing: 0) {
                Text(verbatim: item.name).words(.sub).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                Text(verbatim: FileWords.size(item.size)).words(.small).monospacedDigit().foregroundStyle(Theme.text2)
            }
        }
        .padding(.leading, 12)
        .padding(.trailing, 34)
        .frame(maxWidth: 220, minHeight: 69, maxHeight: 69)
        .fixedSize(horizontal: true, vertical: false)
        .background(Theme.fill)
    }

    @ViewBuilder private var over: some View {
        switch item.state {
        case .uploading(let part):
            ZStack {
                Circle().stroke(Theme.lens, lineWidth: 3)
                Circle().trim(from: 0, to: max(0.05, part)).stroke(Theme.text, style: StrokeStyle(lineWidth: 3, lineCap: .round))
                    .rotationEffect(.degrees(-90))
                    .animation(.linear(duration: 0.2), value: part)
            }
            .frame(width: 26, height: 26)
            .accessibilityElement()
            .accessibilityLabel("Uploading")
        case .failed:
            Button {
                client.attachments.retry(item.id)
            } label: {
                Image(systemName: "arrow.clockwise")
                    .font(.system(size: 17, weight: .bold))
                    .foregroundStyle(Theme.text)
                    .frame(minWidth: 26, maxWidth: item.isImage ? .infinity : 26, maxHeight: .infinity)
                    .contentShape(Rectangle().inset(by: item.isImage ? 0 : -12))
            }
            .buttonStyle(.press)
            .accessibilityLabel("Upload failed, try again")
            .accessibilityIdentifier("tray-retry")
        case .ready: EmptyView()
        }
    }

    private var remove: some View {
        Button {
            withAnimation(.settle) { client.attachments.remove(item.id) }
        } label: {
            Image(systemName: "xmark")
                .font(.system(size: 9, weight: .heavy))
                .foregroundStyle(Theme.onPicture)
                .frame(width: 22, height: 22)
                .background(Theme.pictureScrim, in: .circle)
                .contentShape(Circle().inset(by: -8))
        }
        .buttonStyle(.press)
        .padding(5)
        .accessibilityLabel("Remove \(item.name)")
        .accessibilityIdentifier("tray-remove")
    }

    private var id: String {
        switch item.state {
        case .uploading: "tray-uploading"
        case .failed: "tray-failed"
        case .ready: "tray-item"
        }
    }
}

private struct TrayPicture: View {
    @Environment(Client.self) private var client
    let project: String
    let item: Attachments.Item
    @State private var image: PlatformImage?

    var body: some View {
        Color.clear
            .frame(width: 92, height: 69)
            .overlay { if let image { Image(platform: image).resizable().scaledToFill() } }
            .accessibilityHidden(true)
            .onAppear { if image == nil, let preview = item.preview { image = PlatformImage(data: preview) } }
            .task(id: item.path) {
                if image == nil, !item.path.isEmpty { image = await PlatformImage.ready(from: FileLink.thumb(client.base, project, item.path)) }
            }
    }
}
