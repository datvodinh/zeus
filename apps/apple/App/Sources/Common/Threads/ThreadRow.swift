import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct ThreadRow: View {
    @Environment(Nav.self) private var nav
    let t: ThreadVm
    var asked = false
    var bare = true
    var marked = false
    var line: Text?
    var id = "thread-card"

    /// Where you are is read here and not in the row, or all rows would be drawn again wherever you go.
    var body: some View {
        DrawnThread(t: t, asked: asked, bare: bare, marked: marked, line: line, id: id, on: Kit.wide && nav.top(.thread(t.id)))
    }
}

private struct DrawnThread: View {
    @Environment(Nav.self) private var nav
    let t: ThreadVm
    let asked: Bool
    let bare: Bool
    let marked: Bool
    let line: Text?
    let id: String
    let on: Bool

    var body: some View {
        let phase = t.phase(asked: asked)
        Button {
            nav.open(.thread(t.id), from: zoom)
        } label: {
            if marked, Kit.wide {
                ThreadLines(title: title, line: words(phase), red: phase == .failed, bare: bare, centered: phase == .busy, lines: 2) {
                    if phase == .busy { ThreadFace(t: t, asked: asked, small: true) } else { time(phase) }
                }
            } else if marked {
                ThreadLines(title: title, line: words(phase), red: phase == .failed, bare: bare, lines: 2) {
                    ThreadMark(t: t, asked: asked)
                } aside: {
                    time(phase)
                }
            } else {
                ThreadLines(title: title, line: words(phase), red: phase == .failed, bare: bare, centered: phase == .busy) {
                    if phase == .busy { ThreadFace(t: t, asked: asked) } else { time(phase) }
                }
            }
        }
        .buttonStyle(.lightRow(bare && Kit.wide ? Kit.now.radius.row : 0, on: on))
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
}

struct ThreadMark: View {
    @Environment(AppModel.self) private var model
    let t: ThreadVm
    var asked = false

    var body: some View {
        let mood = t.mood(asked: asked)
        ZStack {
            if let mood {
                Face(model.look(t.project), mood: mood, size: Kit.pick(28, pad: 26, mac: 22)).transition(.opacity)
            } else {
                Image(systemName: "bubble.left")
                    .font(.system(size: Kit.pick(17, pad: 16, mac: 13)))
                    .foregroundStyle(Theme.text3)
                    .transition(.opacity)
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
    /// In the rows of the pane, which have less room than the cards of a chat.
    var small = false

    var body: some View {
        let size: CGFloat = small ? Kit.pick(32, pad: 30, mac: 25) : Kit.pick(32, pad: 32, mac: 26)
        ZStack {
            if let run = client.liveRun(t, asked: asked) {
                LivePicture(run: run, size: picture, radius: Kit.pointer ? small ? 7 : 8 : 10) { face(size) }
            } else {
                face(size)
            }
        }
        .modifier(WatchesRun(t: t, asked: asked))
    }

    private var picture: CGSize {
        small
            ? Kit.pick(CGSize(width: 74, height: 46), pad: CGSize(width: 58, height: 36), mac: CGSize(width: 46, height: 29))
            : Kit.pick(CGSize(width: 74, height: 46), pad: CGSize(width: 66, height: 41), mac: CGSize(width: 52, height: 32))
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
