import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var box: CGFloat = 0

    var body: some View {
        let inbox = client.inbox()
        let queue = InboxQueue(inbox.items, model: model, nav: nav)
        let lost = nav.inboxItem.map { id in inbox.loaded && !inbox.items.contains { $0.isNamed(id) } } ?? false
        let bar = BarName(name: Kit.wide ? "" : "Inbox", plain: true)
        let place: NothingPlace = Kit.wide ? .middle : .rest
        Loading(ready: inbox.loaded, failed: client.loadFailure("the Inbox", loaded: inbox.loaded, model: model, place: place, bar: bar)) {
            if let queue {
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    if Kit.wide {
                        InboxDesk(queue: queue, box: $box)
                    } else {
                        InboxList(items: queue.items, shown: queue.shown, ask: { queue.ask($0, $1) }, remove: { queue.remove($0) })
                    }
                }
            } else {
                Nothing("Nothing needs you", mood: .sleep, place: place).region("inbox-clear").bar(bar)
            }
        } skeleton: {
            ThreadBones().bar(bar)
        }
        .screen()
        .tabPage()
        .region("inbox")
        .modifier(AloneTitle(title: "Inbox", on: nav.desk && !nav.sideShown))
        .overlay(alignment: .bottom) {
            if nav.desk, nav.says { UndoCapsule(over: queue?.shown.about.alone == false ? box : 0) }
        }
        .onChange(of: lost) { _, lost in if lost { nav.inboxItem = nil } }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }
}

/// The title of the list where the list is away, in the same place.
private struct AloneTitle: ViewModifier {
    @Environment(\.deskTop) private var top
    let title: String
    let on: Bool

    func body(content: Content) -> some View {
        content.overlay(alignment: .topLeading) {
            if on {
                SideTitle(title: title)
                    .frame(height: Kit.pointer ? SideList.head : BarLine.side)
                    .padding(.top, Kit.pointer ? 0 : top)
                    .allowsHitTesting(false)
            }
        }
    }
}
