import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct UndoCapsule: View {
    @Environment(AppModel.self) private var model
    /// How high the question's box stands that it must not lie on.
    var over: CGFloat = 0

    var body: some View {
        ZStack {
            if let toast = model.toast {
                capsule(toast)
                    .id(toast.id)
                    .transition(.offset(y: 14).combined(with: .scale(scale: 0.96)).combined(with: .opacity))
            }
        }
        .animation(.settle, value: model.toast)
        .padding(.horizontal, 16)
        .padding(.bottom, over > 0 ? over + DockLow.low() + 10 : Kit.pick(58, pad: 24, mac: 20))
        .animation(.settle, value: over)
    }

    private func capsule(_ toast: AppModel.Toast) -> some View {
        let acts = toast.action != nil
        let project = Kit.wide ? toast.project : nil
        return HStack(spacing: 14) {
            if let project {
                Face(project.isEmpty ? nil : model.look(project), size: Kit.pick(30, pad: 30, mac: 24)).padding(.trailing, Kit.pick(-5, pad: -5, mac: -7))
            }
            Text(toast.text)
                .words(.body, Kit.pointer ? .medium : .semibold)
                .foregroundStyle(Theme.text)
                .lineLimit(2)
                .frame(maxWidth: acts && !Kit.wide ? .infinity : nil, alignment: .leading)
            if let action = toast.action {
                Button(action) {
                    toast.onAction?()
                    model.toast = nil
                }
                .buttonStyle(.quiet.small)
                .accessibilityIdentifier("toast-action")
            }
        }
        .padding(.leading, project == nil ? Kit.pick(20, pad: 18, mac: 16) : Kit.pick(13, pad: 13, mac: 10))
        .padding(.trailing, acts ? Kit.pick(11, pad: 10, mac: 8) : Kit.pick(20, pad: 18, mac: 16))
        .frame(minHeight: acts ? Kit.pick(58, pad: 52, mac: 40) : Kit.pick(44, pad: 44, mac: 34))
        .floats(in: .capsule, touch: true)
        .region(toast.failed ? "action-failed" : "toast")
        .frame(maxWidth: acts ? 420 : nil)
    }
}
