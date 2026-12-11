import ClientKit
import DesignSystem
import SwiftUI

/// The checks on a pull request's head: one row, open by itself when one failed.
struct ChecksWell: View {
    @Environment(\.openURL) private var openURL
    let state: String
    let checks: [Protocol_V1_CheckRun]
    @State private var open: Bool?

    var body: some View {
        let shown = open ?? (state == "failed")
        VStack(spacing: 0) {
            Button {
                withAnimation(.snappy(duration: 0.2)) { open = !shown }
            } label: {
                HStack(spacing: 8) {
                    Text("Checks").font(.scaled(size: 19)).foregroundStyle(Theme.text)
                    Spacer(minLength: 8)
                    CheckMark(state: state)
                    Text(Self.sum(state, checks)).font(.scaled(size: 17)).foregroundStyle(Theme.text2).lineLimit(1)
                    if !shown {
                        Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                    }
                }
                .padding(.horizontal, 16)
                .frame(minHeight: CGFloat(56).grown)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("checks-row")
            if shown {
                ForEach(checks, id: \.name) { c in
                    Sep()
                    if let u = URL(string: c.url), !c.url.isEmpty {
                        Button {
                            openURL(u)
                        } label: {
                            row(c)
                        }
                        .buttonStyle(.plain)
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("check")
                    } else {
                        row(c).accessibilityElement(children: .combine).accessibilityIdentifier("check")
                    }
                }
            }
        }
        .background(Theme.bg2)
        .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
    }

    private func row(_ c: Protocol_V1_CheckRun) -> some View {
        HStack(spacing: 12) {
            CheckMark(state: c.state, tint: Theme.text)
            Text(c.name).font(.scaled(size: 17)).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
            Spacer(minLength: 8)
            Text(c.detail.isEmpty ? Self.word(c.state) : c.detail)
                .font(.scaled(size: 15))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .layoutPriority(1)
        }
        .padding(.horizontal, 16)
        .frame(minHeight: CGFloat(52).grown)
        .contentShape(Rectangle())
    }

    private static func word(_ state: String) -> String {
        switch state {
        case "passed": "Passed"
        case "failed": "Failed"
        case "running": "Running"
        default: "Skipped"
        }
    }

    /// Whether there is anything to say: no checks, or GitHub did not let the broker read them, shows no row.
    static func shows(_ state: String, denied: Bool) -> Bool { !denied && ["passed", "failed", "running"].contains(state) }

    /// What they add up to: "6 passed", "1 failed", "2 running".
    static func sum(_ state: String, _ checks: [Protocol_V1_CheckRun], of noun: String = "") -> String {
        let n = checks.filter { $0.state == state }.count
        guard n > 0 else { return word(state) }
        return noun.isEmpty ? "\(n) \(state)" : "\(n) \(n == 1 ? noun : noun + "s") \(state)"
    }
}

/// A check's glyph: the check, the red × or, while it runs, the ring.
struct CheckMark: View {
    let state: String
    var tint = Theme.text2

    var body: some View {
        Group {
            switch state {
            case "failed":
                Circle().fill(Theme.gitClosed).frame(width: 14, height: 14)
                    .overlay(Image(systemName: "xmark").font(.scaled(size: 7, weight: .heavy)).foregroundStyle(Theme.onDanger))
            case "passed":
                Image(systemName: "checkmark").font(.scaled(size: 12, weight: .semibold)).foregroundStyle(tint).frame(width: 14, height: 14)
            default:
                Circle().strokeBorder(tint, lineWidth: 1.6).frame(width: 10, height: 10).frame(width: 14, height: 14)
            }
        }
        .accessibilityHidden(true)
    }
}
