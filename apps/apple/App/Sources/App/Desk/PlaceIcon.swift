import DesignSystem
import SwiftUI

struct PlaceIcon: View {
    let name: String

    var body: some View {
        let side: CGFloat = Kit.pick(24, pad: 24, mac: 20)
        Group {
            if name.hasPrefix("tab-") {
                Image(name).resizable().frame(width: side, height: side)
            } else {
                Image(systemName: name).font(.system(size: Kit.pick(19, pad: 19, mac: 15), weight: .medium))
            }
        }
        .accessibilityHidden(true)
    }
}
