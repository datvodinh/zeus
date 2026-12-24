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
        .scrollIndicators(.hidden)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("composer-tray")
    }
}

private struct TrayTile: View {
    @Environment(Client.self) private var client
    let project: String
    let item: Attachments.Item

    var body: some View {
        let shown = item.preview.flatMap { PlatformImage(data: $0) }
        let names = shown == nil && !(item.isImage && !item.path.isEmpty)
        VStack(spacing: 4) {
            ZStack {
                Theme.fill
                art(shown).opacity(item.state == .ready ? 1 : 0.5)
                over
            }
            .frame(width: 92, height: 69)
            .pictured(17)
            .overlay(alignment: .topTrailing) { remove }
            if names { Text(item.name).words(.small).foregroundStyle(Theme.text2).lineLimit(1).truncationMode(.middle).frame(width: 88) }
        }
        .frame(width: 92)
        .accessibilityElement(children: .contain)
        .accessibilityLabel(item.name)
        .accessibilityIdentifier(id)
    }

    @ViewBuilder private func art(_ shown: PlatformImage?) -> some View {
        if let shown {
            Image(platform: shown).resizable().scaledToFill().frame(width: 92, height: 69).accessibilityHidden(true)
        } else if item.path.isEmpty {
            Paper { BlankPaper(name: item.name) }
        } else {
            FileArt(project: project, path: item.path, mime: item.mime, size: item.size)
        }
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
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .contentShape(Rectangle())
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
