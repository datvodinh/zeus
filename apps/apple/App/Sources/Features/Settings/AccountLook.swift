import DesignSystem
import SwiftUI
import Tokens

/// Account > Look on iPhone: the mode as three small phones drawn in it, the chosen one ringed, then the accents and
/// Text size. Everything applies at once and nothing moves when it does.
struct AccountLook: View {
    @State private var look = Appearance.shared

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 0) {
                ForEach([AppearanceMode.system, .light, .dark], id: \.self) { mode($0) }
            }
            .padding(.top, 18)
            .padding(.bottom, 12)
            .region("appearance-mode")
            Sep()
            AccentSwatches()
            Sep()
            TextSizeRow()
        }
        .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.card))
        .sensoryFeedback(.selection, trigger: look.mode)
    }

    private func mode(_ m: AppearanceMode) -> some View {
        let on = look.mode == m
        return Button {
            withAnimation(.fade) { look.mode = m }
        } label: {
            VStack(spacing: 8) {
                MiniPhone(scheme: m.scheme)
                    .frame(width: CGFloat(58).kit, height: CGFloat(96).kit)
                    .overlay(
                        RoundedRectangle(cornerRadius: 16, style: .continuous)
                            .strokeBorder(Theme.text, lineWidth: 2.5)
                            .padding(-5)
                            .opacity(on ? 1 : 0)
                    )
                    .padding(5)
                Text(m.name)
                    .font(.scaled(size: 13, weight: on ? .semibold : .regular))
                    .foregroundStyle(on ? Theme.text : Theme.text2)
            }
            .frame(maxWidth: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(m.name)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("appearance-\(m.rawValue)")
    }
}

/// A phone the size of a thumb, drawn in one mode, or split down the middle for the system's.
private struct MiniPhone: View {
    let scheme: ColorScheme?

    var body: some View {
        if let scheme {
            face.environment(\.colorScheme, scheme)
        } else {
            ZStack {
                face.environment(\.colorScheme, .dark)
                face.environment(\.colorScheme, .light).mask {
                    HStack(spacing: 0) {
                        Rectangle()
                        Color.clear
                    }
                }
            }
        }
    }

    private var face: some View {
        let shape = RoundedRectangle(cornerRadius: 12, style: .continuous)
        return VStack(alignment: .leading, spacing: 5) {
            Capsule().fill(Theme.text).frame(width: 22, height: 4)
            RoundedRectangle(cornerRadius: 5, style: .continuous).fill(Theme.bg2).frame(height: 26)
            RoundedRectangle(cornerRadius: 5, style: .continuous).fill(Theme.bg2).frame(height: 14)
            RoundedRectangle(cornerRadius: 5, style: .continuous).fill(Theme.bg2).frame(height: 14)
            Spacer(minLength: 0)
            Capsule().fill(Theme.bg3).frame(height: 8).padding(.horizontal, 6)
        }
        .padding(7)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .background(shape.fill(Theme.bg))
        .overlay(shape.strokeBorder(Theme.sep, lineWidth: 0.5))
        .clipShape(shape)
        .accessibilityHidden(true)
    }
}
