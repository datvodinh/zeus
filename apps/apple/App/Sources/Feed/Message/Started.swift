import CoreFFI
import SwiftUI

struct Started: View {
    @Environment(\.feedPlace) private var place
    let from: [StartedFromVm]
    let brief: String
    let by: String

    var body: some View {
        ForEach(Array(from.enumerated()), id: \.offset) { _, m in
            if !m.files.isEmpty { SentFiles(project: place.project, files: m.files.map(SentFile.init)) }
            if !m.text.isEmpty { Brief(text: m.text, mine: true, id: "you-message", moreId: "start-more") }
        }
        if !brief.isEmpty { Brief(text: brief, mine: by == "you", id: "thread-brief", moreId: "brief-more") }
    }
}
