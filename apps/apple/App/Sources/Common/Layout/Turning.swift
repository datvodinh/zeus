import DesignSystem
import SwiftUI

@MainActor
final class Way {
    private(set) var sign: CGFloat = 1
    private var at: Int?

    func turned(to index: Int) -> Way {
        if let at, at != index { sign = index < at ? -1 : 1 }
        at = index
        return self
    }
}

private struct Turns: Transition {
    let way: Way
    let by: CGFloat

    func body(content: Content, phase: TransitionPhase) -> some View {
        content.offset(x: -phase.value * way.sign * by).opacity(phase.isIdentity ? 1 : 0)
    }
}

struct Turning<Key: Hashable, Page: View>: View {
    let key: Key
    let index: Int
    var by: CGFloat = Kit.wide ? 28 : 64
    @ViewBuilder let page: Page
    @State private var way = Way()

    var body: some View {
        let way = way.turned(to: index)
        ZStack { page.id(key).transition(Turns(way: way, by: by)) }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .animation(.travel, value: key)
    }
}
