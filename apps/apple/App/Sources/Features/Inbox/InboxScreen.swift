import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct InboxScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let inbox = client.inbox()
        let items = inbox.items
        let lost = nav.inboxItem.map { id in inbox.loaded && !items.contains { $0.isNamed(id) } } ?? false
        // The list beside the page has the name over it already.
        let bar = BarName(name: Kit.wide && nav.sideShown ? "" : "Inbox", plain: true)
        let place: NothingPlace = Kit.wide ? .middle : .rest
        Loading(ready: inbox.loaded, failed: client.loadFailure("the Inbox", loaded: inbox.loaded, model: model, place: place, bar: bar)) {
            if let queue = InboxQueue(items, model: model, nav: nav) {
                TimelineView(.periodic(from: .now, by: 30)) { _ in
                    if Kit.wide { InboxDesk(queue: queue) } else { InboxList(items: queue.items, shown: queue.shown, ask: { queue.ask($0, $1) }, remove: { queue.remove($0) }) }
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
        .onChange(of: lost) { _, lost in if lost { nav.inboxItem = nil } }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }
}
