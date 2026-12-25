import CoreFFI
import SwiftUI

struct Started: View {
    @Environment(\.feedPlace) private var place
    let from: [StartedFromVm]
    let brief: String
    let by: String

    var body: some View {
        ForEach(Array(from.enumerated()), id: \.offset) { n, m in
            if !m.files.isEmpty { SentFiles(project: place.project, files: m.files.map(SentFile.init)) }
            if !m.text.isEmpty { Brief(text: m.text, key: "start \(n)", mine: true, id: "you-message", moreId: "start-more") }
        }
        if !brief.isEmpty { Brief(text: brief, key: "brief", by: who, id: "thread-brief", moreId: "brief-more") }
    }

    private var who: String {
        switch by {
        case "coordinator": "Coordinator"
        case "schedule": "Schedule"
        default: ""
        }
    }
}
