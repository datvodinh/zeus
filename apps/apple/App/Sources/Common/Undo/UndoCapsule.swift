import ClientKit
import DesignSystem
import SwiftUI

struct UndoCapsule: View {
    @Environment(AppModel.self) private var model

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
        .padding(.bottom, Kit.pick(58, pad: 24, mac: 20))
    }

    private func capsule(_ toast: AppModel.Toast) -> some View {
        let acts = toast.action != nil
        return HStack(spacing: 14) {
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
        .padding(.leading, Kit.pick(20, pad: 18, mac: 16))
        .padding(.trailing, acts ? Kit.pick(11, pad: 10, mac: 8) : Kit.pick(20, pad: 18, mac: 16))
        .frame(minHeight: acts ? Kit.pick(58, pad: 52, mac: 40) : Kit.pick(44, pad: 44, mac: 34))
        .frame(maxWidth: acts ? 420 : nil)
        .glassEffect(.regular.interactive(), in: .capsule)
        .region(toast.failed ? "action-failed" : "toast")
    }
}
