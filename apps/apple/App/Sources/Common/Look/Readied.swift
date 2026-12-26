import ClientKit
import DesignSystem
import Mochi
import SwiftUI

enum Greeting {
    @MainActor static var face: CGFloat { Kit.pick(140, pad: 136, mac: 128) }
}

extension View {
    /// Draws the faces a project's pages open with before you open them: the one in their bar, and the large one of a chat
    /// in which nothing was said yet.
    func readiesPages(of project: Project) -> some View {
        readies(project.look, size: BarName.face)
            .readies(project.look, mood: project.mood, size: BarName.face)
            .background {
                if !project.hasLastMessage { Color.clear.readies(project.look, mood: .hello, size: Greeting.face, seat: .whole) }
            }
    }
}
