import DesignSystem
import SwiftUI

struct FileCard<Art: View>: View {
    let name: String
    var by = ""
    var fresh = false
    var label = ""
    let action: () -> Void
    @ViewBuilder let art: Art

    var body: some View {
        Button(action: action) {
            VStack(alignment: .leading, spacing: 0) {
                Color.clear
                    .aspectRatio(4 / 3, contentMode: .fit)
                    .overlay { art }
                    .pictured()
                VStack(alignment: .leading, spacing: 0) {
                    Text(name).words(.sub, .semibold).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                    if !by.isEmpty { Text(by).words(.small).foregroundStyle(fresh ? Theme.text : Theme.text2).lineLimit(1) }
                }
                .padding(.horizontal, 2)
                .padding(.top, Kit.pick(8, pad: 7, mac: 6))
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(label.isEmpty ? FileWords.line([name, by]) : label)
        .accessibilityAddTraits(.isButton)
        .accessibilityAction(.default, action)
    }
}

struct FileLine<Art: View>: View {
    let name: String
    var by = ""
    var at = ""
    var fresh = false
    var label = ""
    let action: () -> Void
    @ViewBuilder let art: Art

    var body: some View {
        Button(action: action) {
            HStack(spacing: 12) {
                Color.clear
                    .frame(width: 48, height: 36)
                    .overlay { art }
                    .pictured(5)
                VStack(alignment: .leading, spacing: 1) {
                    Text(name).words(.strong).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
                    if !by.isEmpty { Text(by).words(.small).foregroundStyle(fresh ? Theme.text : Theme.text2).lineLimit(1) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if !at.isEmpty { Text(at).words(.small).monospacedDigit().foregroundStyle(fresh ? Theme.text : Theme.text3) }
            }
            .padding(.leading, 8)
            .padding(.trailing, 12)
            .padding(.vertical, 6)
            .frame(minHeight: 48)
        }
        .buttonStyle(.row(Kit.now.radius.row))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(label.isEmpty ? FileWords.line([name, by, at]) : label)
        .accessibilityAddTraits(.isButton)
        .accessibilityAction(.default, action)
    }
}

struct FileGrid<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        let wide = Kit.wide
        LazyVGrid(
            columns: wide
                ? [GridItem(.adaptive(minimum: 150, maximum: 216), spacing: 12, alignment: .top)]
                : [GridItem(.flexible(), spacing: 12, alignment: .top), GridItem(.flexible(), alignment: .top)],
            alignment: .leading, spacing: Kit.pick(18, pad: 16, mac: 14)
        ) { content }
    }
}
