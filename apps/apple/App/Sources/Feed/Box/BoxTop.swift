import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct BoxTop: Equatable {
    var files: [Attachments.Item] = []
    var quote: Protocol_V1_Quote?
    var editing: MessageRef?
    var replying: MessageRef?
}

struct BoxTopRows: View {
    let top: BoxTop
    let project: String
    let thread: String

    var body: some View {
        if !top.files.isEmpty { Tray(project: project, items: top.files).transition(.opacity) }
        if let q = top.quote {
            BoxLine(words: GitWords.lines(q.path, q.startLine, q.endLine), id: "quote-chip", cancelId: "quote-drop") {
                Quotes.shared.held[thread] = nil
            }
        }
        if top.editing != nil {
            BoxLine(words: "Editing", id: "editing-chip") { MessageActions.shared.cancel() }
        } else if let replying = top.replying {
            BoxLine(words: Plain.firstLine(replying.text), id: "reply-chip") { MessageActions.shared.cancel() }
        }
    }
}
