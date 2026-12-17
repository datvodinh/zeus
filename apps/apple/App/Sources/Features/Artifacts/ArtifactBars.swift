import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The iPhone's bar at the foot of the viewer: Comment, with how many there are, Edit when you can edit the file, and
/// the version, which opens the list of versions.
struct ArtifactFootBar: View {
    let version: Int32
    let count: Int
    let edit: (() -> Void)?
    let comment: () -> Void
    let versions: () -> Void

    var body: some View {
        HStack(spacing: 0) {
            Button(action: comment) {
                HStack(spacing: 7) {
                    Image(systemName: "bubble.left")
                        .font(.scaled(size: 17, weight: .semibold))
                        .overlay(alignment: .topTrailing) {
                            if count > 0 { Badge(count: count, small: true).offset(x: 10, y: -8) }
                        }
                        .padding(.trailing, count > 0 ? 4 : 0)
                        .accessibilityHidden(true)
                    Text("Comment").font(.scaled(size: 16, weight: .semibold))
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Comment")
            .accessibilityValue(count > 0 ? ArtifactWords.pinLabel(count: count, done: false) : "")
            .accessibilityIdentifier("artifact-comment")
            if let edit {
                Button(action: edit) {
                    HStack(spacing: 7) {
                        Image(systemName: "pencil").font(.scaled(size: 17, weight: .semibold)).accessibilityHidden(true)
                        Text("Edit").font(.scaled(size: 16, weight: .semibold))
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("artifact-edit-open")
            }
            Button(action: versions) {
                HStack(spacing: 7) {
                    Image(systemName: "clock.arrow.circlepath").font(.scaled(size: 17, weight: .semibold)).accessibilityHidden(true)
                    Text(verbatim: "v\(version)").font(Theme.mono(16, .semibold))
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Versions")
            .accessibilityValue("v\(version)")
            .accessibilityIdentifier("artifact-versions-open")
        }
        .foregroundStyle(Theme.text)
        .padding(4)
        .frame(height: CGFloat(58).kit)
        .glassEffect(Theme.glass, in: .capsule)
        .padding(.horizontal, 16)
        .padding(.bottom, 8)
    }
}

/// Comment mode's line: what to pick, and Cancel. At the foot on the iPhone; a capsule in the accent on the desk,
/// where a pointer clicks.
struct ArtifactPickBar: View {
    let kind: String
    let desk: Bool
    let cancel: () -> Void

    private var click: Bool {
        #if os(macOS)
            true
        #else
            false
        #endif
    }

    var body: some View {
        let row = HStack(spacing: 12) {
            Text(ArtifactWords.pickHint(kind, click: click))
                .font(.scaled(size: desk ? 14 : 16))
                .foregroundStyle(desk ? Theme.onAccent : Theme.text2)
                .lineLimit(1)
                .accessibilityIdentifier("artifact-pick-hint")
            if !desk { Spacer(minLength: 0) }
            Button(action: cancel) {
                Text("Cancel")
                    .font(.scaled(size: desk ? 14 : 16, weight: .semibold))
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, desk ? 12 : 18)
                    .frame(height: desk ? 32 : 46)
                    .background(Capsule().fill(desk ? Theme.onAccent.opacity(0.16) : Theme.accent))
                    .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("artifact-pick-cancel")
        }
        .padding(.leading, desk ? 18 : 20)
        .padding(.trailing, 6)
        .frame(height: desk ? 44 : CGFloat(58).kit)
        Group {
            if desk {
                row.background(Capsule().fill(Theme.accent)).shadow(color: Theme.shadow.opacity(0.45), radius: 12, y: 8)
            } else {
                row.glassEffect(Theme.glass, in: .capsule).padding(.horizontal, 16)
            }
        }
        .padding(.bottom, desk ? 16 : 8)
        .region("artifact-picking")
    }
}

/// A newer version waits behind "Updated to vN · Show"; one picked from the versions shows "Viewing v3 of 4 · Back to
/// v4".
struct ArtifactNewer: View {
    let shown: Int32
    let live: Int32
    let picked: Bool
    let show: () -> Void

    var body: some View {
        Button(action: show) {
            HStack(spacing: 10) {
                Text(verbatim: picked ? "Viewing v\(shown) of \(live)" : "Updated to v\(live)").font(.scaled(size: 15)).foregroundStyle(Theme.text)
                Text(verbatim: picked ? "Back to v\(live)" : "Show")
                    .font(.scaled(size: 14, weight: .semibold))
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, 12)
                    .frame(height: 30)
                    .background(Capsule().fill(Theme.accent))
            }
            .padding(.leading, 16)
            .padding(.trailing, 5)
            .frame(height: 40)
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass, in: .capsule)
        .padding(.top, 8)
        .transition(.move(edge: .top).combined(with: .opacity))
        .accessibilityIdentifier(picked ? "artifact-looking-back" : "artifact-updated")
    }
}
