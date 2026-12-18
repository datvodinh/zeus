import ClientKit
import Components
import CoreFFI
import DesignSystem
import SwiftUI

/// Who a coordinator's bubble is from (design system 70): the project's Mochi at 20 on the page color and its name in
/// the text color, on top of the words. A thread's posts carry the thread's label and yours are the accent.
struct CoordinatorLabel: View {
    @Environment(AppModel.self) private var model
    let project: String
    var name = "Coordinator"

    var body: some View {
        HStack(spacing: 6) {
            if let p = model.project(project) {
                let a = ProjectLook.avatar(id: p.id, avatar: p.avatar)
                MochiBust(look: a.look, tone: a.tone, size: 20, ground: Theme.bg)
            }
            Text(name)
                .font(.scaled(size: 13, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .accessibilityIdentifier("bubble-label")
        }
        .frame(minHeight: 20)
        .padding(.bottom, 2)
    }
}
