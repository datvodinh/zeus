import ClientKit
import DesignSystem
import SwiftUI

struct Decision: View {
    @Environment(AppModel.self) private var model
    @Environment(\.feedPlace) private var place
    let id: String
    let question: String
    let options: [String]
    let recommended: Int32
    let chosen: Int32

    var body: some View {
        if options.indices.contains(Int(chosen)) {
            Sided(.leading, less: Kit.wide ? 118 : 0) { SaysCard { MarkdownText(Fmt.nice(question)) } }
            Sided(.trailing, most: Kit.wide ? .infinity : 312, part: Kit.wide ? 0.72 : 0.88) {
                MineBubble { InlineText(text: Fmt.nice(options[Int(chosen)]), typed: true).reads() }
            }
        } else {
            AskCard {
                AskWords(question: Fmt.nice(question))
                AskChoices(options: options.map { AskChoice(label: Fmt.nice($0)) }, main: Int(recommended)) { i in
                    Task {
                        await model.run(
                            .decisionAnswer(
                                .with {
                                    $0.stream = place.stream
                                    $0.id = id
                                    $0.chosen = Int32(i)
                                }))
                    }
                }
            }
            .accessibilityIdentifier("decision")
        }
    }
}
