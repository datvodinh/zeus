import DesignSystem
import SwiftUI

struct StepDots: View {
    let count: Int
    let current: Int

    var body: some View {
        HStack(spacing: 6) {
            ForEach(0..<count, id: \.self) { i in
                Capsule().fill(i == current ? Color.white : Theme.fill).frame(width: 24, height: 4)
            }
        }
        .frame(maxWidth: .infinity)
    }
}
