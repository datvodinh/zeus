import DesignSystem
import SwiftUI

struct Bone: View {
    @Environment(\.ground) private var ground
    var width: CGFloat?
    var height: CGFloat = 11
    var radius: CGFloat?

    var body: some View {
        Theme.rounded(radius ?? min(8, height / 2)).fill(ground.fill).frame(width: width, height: height)
    }
}

struct RowBones: View {
    var groups = [3, 2]

    var body: some View {
        Page {
            ForEach(Array(groups.enumerated()), id: \.offset) { group, rows in
                Rows {
                    ForEach(0..<rows, id: \.self) { i in
                        Bone(width: [128, 160, 110, 140][(group + i) % 4]).row()
                    }
                }
            }
        }
    }
}

struct ThreadBones: View {
    var count = 6

    var body: some View {
        VStack(spacing: 0) {
            ForEach(0..<count, id: \.self) { i in
                VStack(alignment: .leading, spacing: 11) {
                    Bone(width: [148, 176, 124, 160, 136, 168][i % 6])
                    Bone(width: [220, 186, 240, 204, 232, 196][i % 6], height: 9)
                }
                .padding(.horizontal, 16)
                .frame(maxWidth: .infinity, minHeight: Kit.pick(66, pad: 60, mac: 48), alignment: .leading)
            }
            Spacer(minLength: 0)
        }
        .frame(maxHeight: .infinity, alignment: .top)
        .screen()
    }
}

struct TileBones: View {
    var count = 6

    var body: some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible())], spacing: 20) {
            ForEach(0..<count, id: \.self) { i in
                VStack(alignment: .leading, spacing: 11) {
                    Bone(height: 1, radius: Kit.now.radius.inner).aspectRatio(4 / 3, contentMode: .fit)
                    Bone(width: [92, 76, 104, 84][i % 4])
                }
            }
        }
        .padding(.horizontal, 16)
        .padding(.top, 4)
        .frame(maxHeight: .infinity, alignment: .top)
        .screen()
    }
}
