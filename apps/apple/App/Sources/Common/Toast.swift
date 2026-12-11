import ClientKit
import DesignSystem
import SwiftUI

/// The one toast: a 50 pt glass capsule 100 pt above the bottom. "✓ Approved" with a tinted Undo for 5 s after an
/// approval, a red "!" with Retry when an action fails.
struct ToastView: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let t = model.toast {
            GlassEffectContainer {
                HStack(spacing: 10) {
                    if t.failed {
                        Image(systemName: "xmark")
                            .font(.scaled(size: 9, weight: .heavy))
                            .foregroundStyle(Theme.onDanger)
                            .frame(width: 18, height: 18)
                            .background(Circle().fill(Theme.danger))
                            .accessibilityLabel("Failed")
                            .accessibilityIdentifier("action-failed")
                    } else if t.action == "Undo" {
                        Image(systemName: "checkmark").font(.scaled(size: 15, weight: .semibold)).accessibilityHidden(true)
                    }
                    Text(t.text).font(.scaled(size: 16, weight: .semibold))
                    if let a = t.action {
                        Button(a) {
                            t.onAction?()
                            model.toast = nil
                        }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("toast-action")
                    }
                }
                .foregroundStyle(Theme.text)
                .padding(.leading, 18)
                .padding(.trailing, t.action == nil ? 18 : 7)
                .frame(height: 50)
                .glassEffect(Theme.glass, in: .capsule)
            }
            .padding(.bottom, 100)
            .region("toast")
            .transition(.scale(scale: 0.9).combined(with: .opacity))
            .id(t.id)
        }
    }
}
