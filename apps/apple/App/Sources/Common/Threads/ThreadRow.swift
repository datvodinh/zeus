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
    var marked = false
    var line: Text?
    var id = "thread-card"
    var action: (() -> Void)?

    var body: some View {
        let phase = t.phase(asked: asked)
        Button {
            if let action { action() } else { nav.open(.thread(t.id), from: zoom) }
        } label: {
            if marked {
                ThreadLines(title: title, line: words(phase), red: phase == .failed, bare: bare, lines: 2) {
                    ThreadMark(t: t, asked: asked)
                } aside: {
                    time(phase)
                }
            } else {
                ThreadLines(title: title, line: words(phase), red: phase == .failed, bare: bare, centered: isDrawn(phase)) {
                    if isDrawn(phase) { ThreadFace(t: t, asked: asked) } else { time(phase) }
                }
            }
        }
        .buttonStyle(.row(bare && Kit.wide ? Kit.now.radius.row : 0, on: Kit.wide && nav.top(.thread(t.id))))
        .zooms(from: zoom)
        .accessibilityElement(children: .combine)
        .accessibilityValue(phase.said)
        .accessibilityIdentifier(id)
    }

    private var zoom: String { "\(id):\(t.id)" }
    private var title: Text { Text(verbatim: t.title) }

    private var count: Text { Text(verbatim: "\(t.planNow)/\(t.planTotal)").monospacedDigit().foregroundStyle(Theme.text3) }

    private func words(_ phase: ThreadIs) -> Text {
        if let line { return line }
        let words = Text(verbatim: t.line(phase))
        return phase == .busy && t.planTotal > 0 ? Text("\(count) \(words)") : words
    }

    private func time(_ phase: ThreadIs) -> RowTime { phase == .paused ? RowTime("Paused") : RowTime(t.updatedMs) }
    private func isDrawn(_ phase: ThreadIs) -> Bool { phase == .busy || phase == .waits || (phase == .asks && !inChat) }
}

struct ThreadMark: View {
    @Environment(AppModel.self) private var model
    let t: ThreadVm
    var asked = false

    var body: some View {
        let mood = t.mood(asked: asked)
        ZStack {
            if let mood {
                Face(model.look(t.project), mood: mood, size: 28).transition(.opacity)
            } else {
                Image(systemName: "bubble.left").font(.system(size: 17)).foregroundStyle(Theme.text3).transition(.opacity)
            }
        }
        .animation(.fade, value: mood == nil)
        .frame(width: RowIcon.wide, height: Role.strong.line)
        .accessibilityHidden(true)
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
            if let run = client.liveRun(t, asked: asked) {
                LivePicture(run: run, size: Self.picture, radius: Kit.pointer ? 8 : 10) { face(size) }
            } else {
                face(size)
            }
        }
        .modifier(WatchesRun(t: t, asked: asked))
    }

    private static var picture: CGSize {
        Kit.pick(CGSize(width: 74, height: 46), pad: CGSize(width: 66, height: 41), mac: CGSize(width: 52, height: 32))
    }

    private func face(_ size: CGFloat) -> some View {
        Face(model.look(t.project), mood: t.mood(asked: asked), size: size, label: t.phase(asked: asked).said)
    }
}

struct WatchesRun: ViewModifier {
    @Environment(Client.self) private var client
    let t: ThreadVm
    let asked: Bool

    func body(content: Content) -> some View {
        content.task(id: "\(t.id) \(t.phase(asked: asked) == .busy)") {
            if t.phase(asked: asked) == .busy { await client.watching([Streams.thread(t.id)]) }
        }
    }
}

extension Client {
    func liveRun(_ t: ThreadVm, asked: Bool) -> String? {
        guard t.phase(asked: asked) == .busy, let screen = thread(t.id).screen, screen.live else { return nil }
        return screen.run
    }
}
