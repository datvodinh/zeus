import ClientKit
import DesignSystem
import SwiftUI

struct AttachPlus: View {
    let project: String
    #if os(iOS)
        @State private var open = false
    #else
        @State private var adding: Adding?
    #endif

    var body: some View {
        #if os(iOS)
            Button {
                open = true
            } label: {
                glyph
            }
            .buttonStyle(.press)
            .accessibilityLabel("Attach")
            .accessibilityIdentifier("composer-plus")
            .modifier(OpensAttach(project: project, open: $open))
        #else
            Menu {
                Button("Files") { adding = .files }.accessibilityIdentifier("attach-files")
                Button("Project Files") { adding = .project }.accessibilityIdentifier("attach-project-files")
            } label: {
                glyph
            }
            .menuOrder(.fixed)
            .menuStyle(.button)
            .buttonStyle(.press)
            .menuIndicator(.hidden)
            .help("Attach")
            .accessibilityLabel("Attach")
            .accessibilityIdentifier("composer-plus")
            .modifier(Adds(project: project, adding: $adding))
        #endif
    }

    private var glyph: some View {
        let side: CGFloat = Kit.pick(44, pad: 44, mac: 28)
        return Image(systemName: "plus")
            .font(.system(size: Kit.pick(19, pad: 16, mac: 14), weight: .semibold))
            .foregroundStyle(Kit.wide ? Theme.text2 : Theme.text)
            .frame(width: side, height: side)
            .contentShape(Circle())
            .accessibilityHidden(true)
    }
}
