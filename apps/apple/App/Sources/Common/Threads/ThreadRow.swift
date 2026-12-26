import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct ThreadRow: View {
    @Environment(Nav.self) private var nav
    let t: ThreadVm
    var asked = false
    var inChat = false
    var bare = true
    var line: Text?
    var id = "thread-card"
    var action: (() -> Void)?

    var body: some View {
        let phase = t.phase(asked: asked)
        Button {
            if let action { action() } else { nav.open(.thread(t.id)) }
        } label: {
            ThreadLines(
                title: Text(verbatim: t.title), line: line ?? Text(verbatim: t.line(phase)), red: phase == .failed, bare: bare,
                centered: isDrawn(phase)
            ) { aside(phase) }
        }
        .buttonStyle(.row(bare && Kit.wide ? Kit.now.radius.row : 0, on: Kit.wide && nav.top(.thread(t.id))))
        .accessibilityElement(children: .combine)
        .accessibilityValue(phase.said)
        .accessibilityIdentifier(id)
    }

    private func isDrawn(_ phase: ThreadIs) -> Bool { phase == .busy || phase == .waits || (phase == .asks && !inChat) }

    @ViewBuilder private func aside(_ phase: ThreadIs) -> some View {
        if isDrawn(phase) {
            ThreadFace(t: t, asked: asked)
        } else {
            Text(phase == .paused ? "Paused" : Fmt.when(t.updatedMs)).words(.sub).monospacedDigit().foregroundStyle(Theme.text3)
        }
    }
}

struct ThreadLines<Aside: View>: View {
    let title: Text
    let line: Text?
    var red = false
    var bare = true
    var centered = false
    var small = false
    @ViewBuilder let aside: Aside

    var body: some View {
        HStack(alignment: centered ? .center : .firstTextBaseline, spacing: 12) {
            VStack(alignment: .leading, spacing: 1) {
                title.words(.strong).foregroundStyle(Theme.text).lineLimit(1)
                line?.words(small ? .small : .sub).foregroundStyle(red ? Theme.danger : Theme.text2).lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            aside.layoutPriority(1)
        }
        .padding(.horizontal, bare ? Kit.pick(16, pad: 16, mac: 12) : Kit.pick(18, pad: 16, mac: 14))
        .padding(.vertical, bare ? Kit.pick(11, pad: 9, mac: 6) : Kit.pick(13, pad: 11, mac: 8))
        .frame(minHeight: Kit.pointer ? 44 : nil)
    }
}

struct ThreadFace: View {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    let t: ThreadVm
    var asked = false

    var body: some View {
        let size: CGFloat = Kit.pick(32, pad: 32, mac: 26)
        ZStack {
            if let run = screen {
                LivePicture(run: run) { face(size) }
            } else {
                face(size)
            }
        }
        .task(id: t.id) { if t.phase(asked: asked) == .busy { await client.watching([Streams.thread(t.id)]) } }
    }

    private var screen: String? {
        guard t.phase(asked: asked) == .busy, let screen = client.thread(t.id).screen, screen.live else { return nil }
        return screen.run
    }

    private func face(_ size: CGFloat) -> some View {
        Face(model.look(t.project), mood: t.mood(asked: asked), size: size, label: t.phase(asked: asked).said)
    }
}

private struct LivePicture<Without: View>: View {
    @Environment(Client.self) private var client
    let run: String
    @ViewBuilder let without: Without
    @State private var image: PlatformImage?

    var body: some View {
        let size = Kit.pick(CGSize(width: 74, height: 46), pad: CGSize(width: 66, height: 41), mac: CGSize(width: 52, height: 32))
        Group {
            if let image {
                Image(platform: image)
                    .resizable()
                    .scaledToFill()
                    .frame(width: size.width, height: size.height)
                    .clipShape(Theme.rounded(Kit.pointer ? 8 : 10))
                    .accessibilityLabel("Using an app")
            } else {
                without
            }
        }
        .task(id: run) {
            if let last = client.lastFrame(run) { image = PlatformImage(data: last.jpeg) }
            for await frame in client.screenFrames(run) { image = PlatformImage(data: frame.jpeg) ?? image }
        }
    }
}
