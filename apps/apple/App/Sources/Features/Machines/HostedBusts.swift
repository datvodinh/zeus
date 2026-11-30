import ClientKit
import DesignSystem
import SwiftUI

/// The face of a computer that runs coordinators only (component 54): the busts of the projects it hosts, at most
/// four, then three and "+N".
struct HostedBusts: View {
    @Environment(AppModel.self) private var model
    let projects: [String]

    var body: some View {
        let hosted = projects.compactMap { model.project($0) }
        let shown = hosted.count > 4 ? Array(hosted.prefix(3)) : hosted
        HStack(spacing: 12) {
            ForEach(shown, id: \.id) { MochiAvatar(project: $0, size: 40) }
            if hosted.count > shown.count {
                Text("+\(hosted.count - shown.count)").font(.system(size: 17, design: .monospaced)).foregroundStyle(Theme.text2)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(hosted.map(\.name).joined(separator: ", "))
        .accessibilityIdentifier("coordinator-face")
    }
}
