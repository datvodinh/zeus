import SwiftUI

struct UpTo<Content: View>: View {
    private let most: CGFloat
    private let content: Content
    @State private var high: CGFloat = 0

    init(_ most: CGFloat, @ViewBuilder content: () -> Content) {
        self.most = most
        self.content = content()
    }

    var body: some View {
        ScrollView {
            content
                .frame(maxWidth: .infinity, alignment: .leading)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    high = $0
                }
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollIndicators(.hidden)
        .frame(height: min(max(high, 1), most))
    }
}
