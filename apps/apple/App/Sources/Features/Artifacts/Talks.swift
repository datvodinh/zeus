import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

struct PartRef: Identifiable, Equatable {
    let anchor: String
    let label: String
    var id: String { anchor }
}

struct Talks {
    let all: ArtifactCommentsVm
    let thread: String
    let look: Look?

    func pin(_ anchor: String) -> CommentPinVm? { all.pins.first { $0.anchor == anchor } }
    func waits(_ anchor: String) -> Bool { all.comments.contains { $0.pin == anchor && $0.toAgent && !$0.answered } }
    func on(_ anchor: String) -> [ArtifactCommentVm] { anchor.isEmpty ? all.comments : all.comments.filter { $0.pin == anchor } }
}

extension ArtifactBodyVm {
    var anchors: [String] {
        let all = slides.map(\.anchor) + (table?.rows.map(\.anchor) ?? []) + (diagram?.nodes.map(\.anchor) ?? []) + items.map(\.anchor)
        return (all + sections.map(\.anchor)).filter { !$0.isEmpty }
    }
}

extension Protocol_V1_ArtifactCommentPost {
    mutating func on(_ a: ArtifactVm, _ anchor: String, _ label: String, _ text: String, toAgent: Bool) {
        project = a.project
        name = a.name
        version = a.version
        self.anchor = anchor
        self.label = label
        self.text = text
        self.toAgent = toAgent
    }
}

struct CommentSheet<Panel: View>: ViewModifier {
    @Binding var at: PartRef?
    @ViewBuilder let panel: (PartRef) -> Panel

    func body(content: Content) -> some View {
        content.sheet(item: Binding(get: { Kit.wide ? nil : at }, set: { at = $0 }), content: panel)
    }
}
