import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A step's full output, pushed from "Full Output" in an opened step row: the same page the Mac's popover shows.
struct CallScreen: View {
    @Environment(Client.self) private var client
    let thread: String
    let call: String

    var body: some View {
        let tv = client.thread(thread)
        let entry = Feed.rows(tv.items, inThread: true).lazy.compactMap { row -> CallEntry? in
            guard case .calls(_, let list) = row else { return nil }
            return list.first { $0.id == call }
        }.first
        let step = client.steps(thread).rows.first { $0.call == call }
        ScrollView {
            if let entry {
                CallPage(entry: entry, step: step, running: (tv.thread?.inTurn ?? false) && entry.call?.running == true)
            }
        }
        .region("call-screen")
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(entry.map { CallRow.title($0, step, running: false) } ?? "")
        .inlineTitle()
    }
}
