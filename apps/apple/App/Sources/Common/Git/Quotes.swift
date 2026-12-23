import ClientKit
import SwiftUI

@MainActor
@Observable
final class Quotes {
    static let shared = Quotes()
    var held: [String: Protocol_V1_Quote] = [:]
    var asked = ""

    func ask(_ thread: String, _ quote: Protocol_V1_Quote?) {
        guard let quote else { return }
        held[thread] = quote
        asked = thread
    }
}
