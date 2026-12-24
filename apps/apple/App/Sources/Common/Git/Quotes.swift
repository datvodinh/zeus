import AppRules
import ClientKit
import SwiftUI

@MainActor
@Observable
final class Quotes {
    static let shared = Quotes()
    var held: [String: Protocol_V1_Quote] = [:]
    var asked = ""

    func ask(_ thread: String, _ path: String, _ lines: [PatchLine]) {
        guard let quote = Patch.quote(lines) else { return }
        held[thread] = .with {
            $0.path = path
            $0.side = quote.side
            $0.startLine = quote.from
            $0.endLine = quote.to
            $0.text = quote.text
        }
        asked = thread
    }
}
