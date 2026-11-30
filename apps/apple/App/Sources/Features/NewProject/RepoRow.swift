import DesignSystem
import SwiftUI

/// A repository you can give a new project: its name, its computers, and a check when it is picked.
struct RepoRow: View {
    let name: String
    let places: String
    let on: Bool
    let tap: () -> Void

    var body: some View {
        Button(action: tap) {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(name).font(.scaled(size: 19)).foregroundStyle(Theme.text)
                    Text(places).font(.scaled(size: 16)).foregroundStyle(Theme.text2)
                }
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: "checkmark")
                    .font(.scaled(size: 20, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .opacity(on ? 1 : 0)
                    .frame(width: 24)
            }
            .padding(.horizontal, Theme.S.cell)
            .padding(.vertical, 6)
            .frame(minHeight: Theme.mac ? 58 : CGFloat(64).grown)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("\(name), \(places)")
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("repo")
    }
}
