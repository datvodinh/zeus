import AppRules
import ClientKit
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

struct AttachPlus: View {
    let project: String
    var pick: ModelPick?
    @State private var adding: Adding?

    var body: some View {
        let side: CGFloat = Kit.pick(44, pad: 40, mac: 28)
        Menu {
            #if os(iOS)
                Button("Photos") { adding = .photos }.accessibilityIdentifier("attach-photos")
                if UIImagePickerController.isSourceTypeAvailable(.camera) {
                    Button("Camera") { adding = .camera }.accessibilityIdentifier("attach-camera")
                }
            #endif
            Button("Files") { adding = .files }.accessibilityIdentifier("attach-files")
            Button("Project Files") { adding = .project }.accessibilityIdentifier("attach-project-files")
            if let pick {
                Divider()
                Button {
                    adding = .model
                } label: {
                    Text("Model")
                    ModelName(pick: pick)
                }
                .accessibilityIdentifier("attach-model")
            }
        } label: {
            Image(systemName: "plus")
                .font(.system(size: Kit.pick(19, pad: 18, mac: 14), weight: .semibold))
                .foregroundStyle(Kit.pointer ? Theme.text2 : Theme.text)
                .frame(width: side, height: side)
                .contentShape(Circle())
                .accessibilityHidden(true)
        }
        .menuOrder(.fixed)
        .menuStyle(.button)
        .buttonStyle(.press)
        .menuIndicator(.hidden)
        .help("Attach")
        .accessibilityLabel("Attach")
        .accessibilityIdentifier("composer-plus")
        .modifier(Adds(project: project, adding: $adding))
        .sheet(isPresented: Binding(get: { adding == .model }, set: { if !$0 { adding = nil } })) {
            if let pick { ModelSheet(pick: pick) }
        }
    }
}
