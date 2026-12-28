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
                Nothing("Nothing needs you", mood: .sleep, place: place).region("inbox-clear").bar(BarName(name: "Inbox", plain: true))
            }
        } skeleton: {
            ThreadBones().bar(bar)
        }
        .screen()
        .tabPage()
        .region("inbox")
        .overlay(alignment: .bottom) {
            if nav.desk, nav.says { UndoCapsule(over: queue?.shown.about.alone == false ? box : 0) }
        }
        .task(id: "inbox") { await client.watching([Streams.inbox, Streams.fleet]) }
    }
}
