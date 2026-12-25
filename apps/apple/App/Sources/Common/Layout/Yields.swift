import SwiftUI

struct Yields<Picture: View>: View {
    let size: CGFloat
    let least: CGFloat
    @ViewBuilder let picture: Picture

    var body: some View {
        GeometryReader { room in
            picture
                .scaleEffect(min(1, room.size.height / size))
                .position(x: room.size.width / 2, y: room.size.height / 2)
        }
        .frame(minHeight: least, idealHeight: least, maxHeight: size)
    }
}
