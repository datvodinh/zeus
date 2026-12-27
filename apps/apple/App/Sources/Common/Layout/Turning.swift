import DesignSystem
import SwiftUI

@MainActor
final class Way {
    private(set) var sign: CGFloat = 1
    private(set) var turns = 0
    private var at: Int?

    func turned(to index: Int) -> Way {
        if let at, at != index {
            sign = index < at ? -1 : 1
            turns += 1
        }
        at = index
        return self
    }
}

struct Turning<Key: Hashable, Page: View>: View {
    let key: Key
    let keys: [Key]
    var by: CGFloat = Kit.wide ? 28 : 64
    @ViewBuilder let page: (Key) -> Page
    @State private var way = Way()
    @State private var been: [Key] = []

    var body: some View {
        let at = keys.firstIndex(of: key) ?? 0
        let way = way.turned(to: at)
        ZStack {
            ForEach(Array(keys.enumerated()), id: \.element) { i, one in
                if one == key || been.contains(one) {
                    page(one)
                        .offset(x: CGFloat((i - at).signum()) * by)
                        .opacity(i == at ? 1 : 0)
                        .allowsHitTesting(i == at)
                        .accessibilityHidden(true, isEnabled: i != at)
                        .transition(.offset(x: way.sign * by).combined(with: .opacity))
                }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .animation(.travel, value: key)
        .onChange(of: key, initial: true) { was, now in
            if !been.contains(now) { been.append(now) }
            if was != now { Keyboard.hide() }
        }
    }
}
