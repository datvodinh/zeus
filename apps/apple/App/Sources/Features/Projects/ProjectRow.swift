import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct ProjectRow: View {
    let project: Project

    var body: some View {
        let roomy = TextScale.shared.roomy
        let time = Text(project.muted && !project.archived ? "Muted" : Fmt.when(project.lastAt))
        HStack(spacing: Kit.pick(14, pad: 14, mac: 12)) {
            Face(project.look, mood: project.mood, size: Kit.pick(62, pad: 62, mac: 40))
                .readies(project.look, mood: project.mood, size: BarName.face)
            VStack(alignment: .leading, spacing: 1) {
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    Text(project.name).words(.name).foregroundStyle(Theme.text).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
                    if !roomy { aside(time) }
                }
                Text(project.lastWords)
                    .words(.sub)
                    .foregroundStyle(project.asks || project.unread > 0 ? Theme.text : Theme.text2)
                    .lineLimit(Kit.pointer ? 1 : 2)
                    .multilineTextAlignment(.leading)
                if roomy { aside(time) }
            }
        }
        .padding(.horizontal, Kit.pick(16, pad: 16, mac: 14))
        .padding(.vertical, Kit.pick(11, pad: 11, mac: 8))
        .frame(maxWidth: .infinity, minHeight: Kit.pick(88, pad: 88, mac: 58), alignment: .leading)
        .accessibilityElement(children: .combine)
        .accessibilityValue(project.mood == .ask ? "Needs you" : project.mood == .work ? "At work" : "")
    }

    private func aside(_ words: Text) -> some View {
        words.words(.sub).monospacedDigit().foregroundStyle(Theme.text3).fixedSize()
    }
}

struct ProjectBones: View {
    var body: some View {
        VStack(spacing: 0) {
            ForEach(0..<6, id: \.self) { i in
                HStack(spacing: 14) {
                    Circle().fill(Theme.bg2).frame(width: 62, height: 62)
                    VStack(alignment: .leading, spacing: 9) {
                        Bone(width: [118, 96, 132, 104, 88, 122][i], height: 16)
                        Bone(width: [236, 208, 180, 224, 196, 160][i])
                        if i.isMultiple(of: 3) { Bone(width: 90) }
                    }
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 16)
                .frame(height: 88)
            }
            Spacer(minLength: 0)
        }
    }
}
