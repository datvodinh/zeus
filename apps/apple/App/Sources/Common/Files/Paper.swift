import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var onPaper = false
}

struct Paper<Content: View>: View {
    private let content: Content

    init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    var body: some View {
        GeometryReader { box in
            let scale = max(0.01, box.size.width / 360)
            content
                .padding(.horizontal, 30)
                .padding(.vertical, 28)
                .frame(width: 360, height: box.size.height / scale, alignment: .topLeading)
                .clipped()
                .scaleEffect(scale, anchor: .topLeading)
        }
        .background(Theme.paper)
        .environment(\.colorScheme, .light)
        .environment(\.onPaper, true)
        .allowsHitTesting(false)
        .accessibilityHidden(true)
    }
}

struct BlankPaper: View {
    var name = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if !name.isEmpty {
                Text(name).font(.system(size: 25, weight: .bold)).foregroundStyle(Theme.text).lineLimit(1).padding(.bottom, 6)
            }
            ForEach([92, 100, 64, 96, 88, 100, 72, 40], id: \.self) { part in
                Capsule().fill(Theme.off).frame(width: 300 * CGFloat(part) / 100, height: 7)
            }
        }
    }
}
