import DesignSystem
import SwiftUI

struct PictureDoc: View {
    let name: String
    private let image: PlatformImage?
    @State private var scale: CGFloat = 1
    @State private var base: CGFloat = 1
    @State private var offset = CGSize.zero
    @State private var last = CGSize.zero
    @State private var fill = false

    init(data: Data, name: String) {
        self.name = name
        image = PlatformImage(data: data)
    }

    var body: some View {
        GeometryReader { box in
            if let image {
                Image(platform: image)
                    .resizable()
                    .accessibilityHidden(true)
                    .aspectRatio(contentMode: fill ? .fill : .fit)
                    .frame(width: box.size.width, height: box.size.height)
                    .clipped()
                    .scaleEffect(scale)
                    .offset(offset)
                    .gesture(pinch)
                    .simultaneousGesture(drag)
                    .onTapGesture(count: 2, perform: turn)
            }
        }
        .contentShape(Rectangle())
        .clipped()
        .accessibilityElement()
        .accessibilityLabel(name)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("file-image")
    }

    private var pinch: some Gesture {
        MagnifyGesture()
            .onChanged { scale = max(1, base * $0.magnification) }
            .onEnded { _ in
                base = scale
                if scale == 1 { still() }
            }
    }

    private var drag: some Gesture {
        DragGesture()
            .onChanged { v in
                guard scale > 1 else { return }
                offset = CGSize(width: last.width + v.translation.width, height: last.height + v.translation.height)
            }
            .onEnded { _ in last = offset }
    }

    private func turn() {
        withAnimation(.settle) {
            if scale == 1 { fill.toggle() }
            scale = 1
            base = 1
            still()
        }
    }

    private func still() {
        offset = .zero
        last = .zero
    }
}
