import AppRules
import DesignSystem
import SwiftUI

struct FileRow: View {
    let icon: KindIcon
    let name: String
    var line = ""
    var at: Int64 = 0
    var fresh = false
    var bare = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            ThreadLines(
                title: Text(verbatim: name), line: line.isEmpty ? nil : Text(verbatim: line).foregroundStyle(fresh ? Theme.text : Theme.text2), bare: bare,
                cut: .middle
            ) {
                RowIcon(icon)
            } aside: {
                RowTime(at)
            }
        }
        .buttonStyle(.lightRow(bare && Kit.wide ? Kit.now.radius.row : 0))
        .iconInset()
        .accessibilityElement(children: .combine)
    }
}
