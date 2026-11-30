import DesignSystem
import SwiftUI

/// How many agents are on: "All", "5 of 6" with the digits in mono, or "None".
struct ApproveCount: View {
    let on: Int
    let of: Int

    var body: some View {
        if on == 0 {
            Text("None")
        } else if on == of {
            Text("All")
        } else {
            Text("\(Text(verbatim: "\(on)").font(Theme.mono(17))) of \(Text(verbatim: "\(of)").font(Theme.mono(17)))")
        }
    }
}
