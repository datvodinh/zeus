import SwiftUI

extension View {
    func steady() -> some View { frame(minWidth: 0, maxWidth: .infinity, minHeight: 0, maxHeight: .infinity) }
}
